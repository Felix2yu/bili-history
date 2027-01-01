<script>
  import { onDestroy, untrack } from 'svelte';
  import { showNotify } from '~/lib/vant-shim.svelte';
  import {
    generateLoginQRCode,
    getQRCodeImageURL,
    getQRCodeImageBlob,
    pollQRCodeStatus,
    getLoginStatus
  } from '~/utils/api';
  import { toClass } from '~/utils/dom';
  let { show = false, onUpdateShow = undefined, onLoginSuccess = undefined } = $props();

  // 登录相关状态
  let qrcodeKey = $state('');
  let qrcodeImageUrl = $state('');
  let qrcodeExpired = $state(false);
  let loginStatus = $state(86101); // 初始状态：未扫码
  let pollingInterval = $state(null);
  let pollingErrors = $state(0);

  // 登录状态文本
  let loginStatusText = $derived.by(() => {
    switch (loginStatus) {
      case 0:
        return '登录成功';
      case 86038:
        return '二维码已失效';
      case 86090:
        return '已扫码，请在手机上确认';
      case 86101:
        return '请使用B站APP扫描二维码登录';
      default:
        return '获取二维码中...';
    }
  });

  // 状态样式
  let statusClass = $derived.by(() => {
    switch (loginStatus) {
      case 0:
        return 'text-green-500';
      case 86038:
        return 'text-red-500';
      case 86090:
        return 'text-accent';
      default:
        return 'text-gray-500';
    }
  });

  // 开始轮询
  const startPolling = () => {
    if (pollingInterval) {
      clearInterval(pollingInterval);
    }

    let attempts = 0;
    const maxAttempts = 90; // 180秒内尝试90次
    pollingErrors = 0; // 重置错误计数

    pollingInterval = setInterval(async () => {
      try {
        if (!qrcodeKey) {
          console.error('缺少qrcode_key参数');
          clearInterval(pollingInterval);
          showNotify({
            type: 'danger',
            message: '登录参数错误,请刷新页面重试'
          });
          return;
        }

        const response = await pollQRCodeStatus(qrcodeKey);

        if (!response?.data) {
          throw new Error('服务器响应格式错误');
        }

        if (response.data.status === 'success' && response.data.data) {
          const code = response.data.data.code;
          if (typeof code === 'undefined') {
            throw new Error('响应中缺少状态码');
          }

          loginStatus = code;
          pollingErrors = 0;

          if (loginStatus === 0) {
            // 登录成功
            clearInterval(pollingInterval);
            showNotify({
              type: 'success',
              message: '登录成功'
            });

            // 获取用户信息并发送登录成功事件
            try {
              const userResponse = await getLoginStatus();
              if (userResponse.data && userResponse.data.code === 0) {
                console.log('登录对话框获取到用户信息:', userResponse.data);
                // 发送登录成功事件，并传递用户信息
                onLoginSuccess?.(userResponse.data.data);
              } else {
                // 如果获取用户信息失败，仍然发送登录成功事件
                onLoginSuccess?.();
              }
            } catch (error) {
              console.error('获取用户信息失败:', error);
              // 如果出错，仍然发送登录成功事件
              onLoginSuccess?.();
            }

            // 关闭弹窗
            setTimeout(() => {
              handleClose();
            }, 1000);
          } else if (loginStatus === 86038) {
            // 二维码失效
            clearInterval(pollingInterval);
            qrcodeExpired = true;
            showNotify({
              type: 'warning',
              message: '二维码已失效,请点击刷新'
            });
          } else if (loginStatus === 86090) {
            // 已扫码待确认
            showNotify({
              type: 'primary',
              message: '已扫码,请在手机上确认'
            });
          }
        } else {
          const errorMsg = response.data.detail || response.data.message || '获取状态失败';
          throw new Error(errorMsg);
        }

        attempts++;
        if (attempts >= maxAttempts) {
          clearInterval(pollingInterval);
          qrcodeExpired = true;
          loginStatus = 86038;
          showNotify({
            type: 'warning',
            message: '登录超时,请重新获取二维码'
          });
        }
      } catch (error) {
        console.error('轮询出错:', error);
        pollingErrors++;

        if (error.response?.status === 500) {
          clearInterval(pollingInterval);
          qrcodeExpired = true;
          showNotify({
            type: 'danger',
            message: '服务器错误,请稍后重试'
          });
          return;
        }

        if (pollingErrors >= 3) {
          clearInterval(pollingInterval);
          qrcodeExpired = true;
          showNotify({
            type: 'danger',
            message: '网络异常,请检查网络后重试'
          });
        }
      }
    }, 2000);
  };

  // 获取二维码
  const getQRCode = async () => {
    try {
      const response = await generateLoginQRCode();

      if (!response?.data) {
        throw new Error('服务器响应格式错误');
      }

      if (response.data.status === 'success' && response.data.data?.qrcode_key) {
        qrcodeKey = response.data.data.qrcode_key;

        try {
          // 使用axios获取二维码图片（带API密钥验证）
          qrcodeImageUrl = await getQRCodeImageBlob();
        } catch (imgError) {
          console.error('获取二维码图片失败:', imgError);
          // 如果获取图片失败，回退到直接使用URL
          qrcodeImageUrl = getQRCodeImageURL();
        }

        qrcodeExpired = false;
        loginStatus = 86101;
        pollingErrors = 0;
        startPolling();
      } else {
        const errorMsg = response.data.detail || response.data.message || '获取二维码失败';
        throw new Error(errorMsg);
      }
    } catch (error) {
      console.error('获取二维码失败:', error);
      showNotify({
        type: 'danger',
        message:
          error.response?.status === 500
            ? '服务器错误,请稍后重试'
            : `获取二维码失败: ${error.message}`
      });
      qrcodeExpired = true;
    }
  };

  // 刷新二维码
  const refreshQRCode = () => {
    if (pollingInterval) {
      clearInterval(pollingInterval);
    }
    getQRCode();
  };

  // 关闭弹窗
  const handleClose = () => {
    onUpdateShow?.(false);
    // 清理轮询
    if (pollingInterval) {
      clearInterval(pollingInterval);
    }

    // 如果是blob URL，需要释放
    if (qrcodeImageUrl && qrcodeImageUrl.startsWith('blob:')) {
      URL.revokeObjectURL(qrcodeImageUrl);
    }

    // 重置状态
    qrcodeKey = '';
    qrcodeImageUrl = '';
    qrcodeExpired = false;
    loginStatus = 86101;
    pollingErrors = 0;
  };

  // 监听show变化
  const watch0Source = () => show;
  let watch0Prev;
  let watch0Ready = false;
  $effect(() => {
    const watch0Next = watch0Source();
    if (!watch0Ready) {
      watch0Ready = true;
      watch0Prev = watch0Next;
      return;
    }
    if (Object.is(watch0Next, watch0Prev)) return;
    watch0Prev = watch0Next;
    untrack(() =>
      ((newVal) => {
        if (newVal) {
          getQRCode();
        } else {
          handleClose();
        }
      })(watch0Next)
    );
  });

  // 组件卸载时清除轮询和释放资源
  onDestroy(() => {
    if (pollingInterval) {
      clearInterval(pollingInterval);
    }

    // 释放blob URL
    if (qrcodeImageUrl && qrcodeImageUrl.startsWith('blob:')) {
      URL.revokeObjectURL(qrcodeImageUrl);
    }
  });

  // 定义组件选项
</script>

{#if show}
  <div class="fixed inset-0 z-50 flex items-center justify-center">
    <div
      class="absolute inset-0 bg-black/50"
      onclick={(e, ...rest) => {
        handleClose(e, ...rest);
      }}
    ></div>
    <div class="relative max-h-[90vh] w-[360px] overflow-y-auto rounded-lg bg-white shadow-xl">
      <button
        class="absolute top-4 right-4 text-gray-400 hover:text-gray-500"
        onclick={(e, ...rest) => {
          handleClose(e, ...rest);
        }}
      >
        <svg class="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
          <path
            stroke-linecap="round"
            stroke-linejoin="round"
            stroke-width="2"
            d="M6 18L18 6M6 6l12 12"
          ></path>
        </svg>
      </button>
      <div class="p-6 pb-0">
        <h3 class="text-lg font-medium text-gray-900">账号登录</h3>
        <p class="mt-2 text-sm text-gray-500">扫描二维码登录B站账号</p>
      </div>
      <div class="flex flex-col items-center space-y-4 p-6">
        {#if qrcodeKey}
          <div class="relative">
            <img
              class="h-48 w-48 rounded-lg shadow-sm"
              src={qrcodeImageUrl}
              alt="登录二维码"
            />{#if qrcodeExpired}
              <div class="absolute inset-0 flex items-center justify-center rounded-lg bg-black/50">
                <button
                  class="rounded-md bg-white px-4 py-2 text-sm text-gray-900 hover:bg-gray-50"
                  onclick={(e, ...rest) => {
                    refreshQRCode(e, ...rest);
                  }}
                >
                  点击刷新
                </button>
              </div>
            {/if}
          </div>
        {/if}
        <div class={toClass('text-sm', statusClass)}>{loginStatusText}</div>
        {#if !qrcodeKey || qrcodeExpired}
          <button
            class="rounded-md px-4 py-2 text-sm text-accent transition-colors duration-200 hover:bg-accent/5"
            onclick={(e, ...rest) => {
              refreshQRCode(e, ...rest);
            }}
          >
            {qrcodeKey ? '重新获取二维码' : '获取登录二维码'}
          </button>
        {/if}
      </div>
    </div>
  </div>
{/if}
