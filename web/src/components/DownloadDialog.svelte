<script>
  import { trackDeep } from '~/utils/reactivity';
  import { onDestroy, tick, untrack } from 'svelte';
  import {
    downloadVideo,
    checkFFmpeg,
    downloadFavorites,
    getFavoriteContents,
    downloadUserVideos,
    batchDownloadVideos,
    downloadCollection,
    getVideoInfo
  } from '~/utils/api';
  import { showNotify } from '~/lib/vant-shim.svelte';
  import { confirmDialog } from '~/composables/useConfirm.svelte';
  import { normalizeImageUrl } from '~/utils/imageUrl.js';
  import { toClass } from '~/utils/dom';
  import VantProgress from '~/lib/VantProgress.svelte';
  let {
    show = false,
    videoInfo = { title: '', author: '', bvid: '', cover: '', cid: 0 },
    defaultOnlyAudio = false,
    upUserVideos = [],
    isBatchDownload = false,
    batchVideos = [],
    currentVideoIndex = 0,
    onUpdateShow = undefined,
    onDownloadComplete = undefined,
    onUpdateCurrentVideoIndex = undefined
  } = $props();

  // 下载相关状态
  let downloadStarted = $state(false);
  let isDownloading = $state(false);
  let downloadError = $state(false);
  let downloadCanceled = $state(false);
  let downloadLogs = $state([]);

  // 添加日志（过滤掉"下载完成"，由状态栏统一显示）
  const addLog = (content) => {
    if (content === '下载完成') return;
    downloadLogs.push(content);
  };

  // 下载状态文本
  let downloadStatus = $derived.by(() => {
    if (!downloadStarted) return '准备就绪';
    if (downloadError) return '下载出错';
    if (isDownloading) return '下载中...';
    if (downloadCanceled) return '已取消下载';
    return '下载完成';
  });

  // SSE 结构化事件：progress 驱动进度条，done 决定完成/失败/取消态
  const handleDownloadEvent = (evt) => {
    if (!evt || typeof evt !== 'object') return;
    if (evt.type === 'progress') {
      progressPercent = Math.max(0, Math.min(100, Number(evt.percent) || 0));
      progressSpeedBps = Number(evt.speed_bps) || 0;
      progressKind = evt.kind || '';
    } else if (evt.type === 'done') {
      isDownloading = false;
      if (evt.event === 'ok') {
        progressPercent = 100;
        showDownloadCompleteNotify();
        onDownloadComplete?.();
      } else if (evt.event === 'error') {
        downloadError = true;
      } else if (evt.event === 'cancel') {
        if (!downloadCanceled) {
          downloadCanceled = true;
          downloadLogs.push('已取消下载');
        }
      }
      // 主动断开流，释放 reader
      abortController?.abort();
    }
  };

  const cancelDownload = () => {
    if (!isDownloading) return;
    isDownloading = false;
    downloadCanceled = true;
    downloadLogs.push('已取消下载');
    abortController?.abort();
  };

  // 获取下载标题
  const getDownloadTitle = () => {
    if (videoInfo.is_collection_download) {
      return '下载合集';
    } else if (isBatchDownload) {
      return '批量下载视频';
    } else if (isFavoriteFolder) {
      return '下载收藏夹';
    } else {
      return '下载视频';
    }
  };

  // 日志容器引用
  let logContainer = $state.raw(null);

  // FFmpeg 状态
  let ffmpegStatus = $state(null);

  // 检查 FFmpeg 安装状态
  const checkFFmpegStatus = async () => {
    try {
      const response = await checkFFmpeg();
      if (response.data) {
        const data = response.data.data || response.data;
        ffmpegStatus = {
          installed: data.installed || false,
          version: data.version || ''
        };
      }
    } catch (error) {
      console.error('检查 FFmpeg 失败:', error);
    }
  };

  // 下载封面选项
  let downloadCover = $state(false);
  // 仅下载音频选项
  let onlyAudio = $state(false);
  // 附加内容开关
  let danmaku = $state(false);
  let subtitle = $state(false);

  // 画质选择（value 为 DASH 画质 id，codec 随选项带出）
  let streamOptions = $state([]);
  let selectedStreamId = $state(null);
  // 音质选择
  let audioOptions = $state([]);
  let selectedAudioId = $state(null);
  // 分P选择：0=默认第1P，'all'=全部P，其余为具体页码
  let videoPages = $state([]);
  let selectedPage = $state(0);

  // 下载进度
  let progressPercent = $state(0);
  let progressSpeedBps = $state(0);
  let progressKind = $state('');
  const kindLabels = {
    video: '视频流',
    audio: '音频流',
    cover: '封面',
    danmaku: '弹幕',
    subtitle: '字幕'
  };
  let progressKindLabel = $derived(kindLabels[progressKind] || '下载中');
  let progressSpeedText = $derived(`${(progressSpeedBps / 1024 / 1024).toFixed(1)} MB/s`);

  const formatPageDuration = (seconds) => {
    const total = Math.max(0, Math.floor(Number(seconds) || 0));
    const m = Math.floor(total / 60);
    const s = total % 60;
    return `${m}:${String(s).padStart(2, '0')}`;
  };

  // 取消下载用
  let abortController = null;

  // 当前正在下载的视频信息
  let currentVideoTitle = $state('');
  let currentVideoCover = $state('');
  let currentVideoAuthor = $state('');
  let currentVideoBvid = $state('');

  let _videoTitles = $state([]); // 存储所有检测到的视频标题

  // 存储收藏夹中所有视频信息
  let favoriteVideos = $state([]);
  // 当前正在下载的视频索引
  let favoriteVideoIndex = $state(-1);
  // 收藏夹的页码信息
  let favoritePageInfo = $state({
    page: 1,
    pageSize: 40,
    totalCount: 0,
    totalPage: 0,
    hasMore: false
  });
  // 加载收藏夹内容状态
  let _loadingFavorites = $state(false);

  // 是否是收藏夹
  let isFavoriteFolder = $derived.by(() => {
    return !!videoInfo.is_favorite_folder;
  });

  // 预加载收藏夹所有视频
  const preloadFavoriteVideos = async () => {
    if (!isFavoriteFolder || !videoInfo.fid) return;

    try {
      _loadingFavorites = true;
      downloadLogs.push('INFO 正在获取收藏夹内容，请稍候...');

      // 先获取基本信息，确定总视频数
      try {
        const initialResponse = await getFavoriteContents({
          media_id: videoInfo.fid,
          pn: 1,
          ps: 1 // 只获取一个视频，主要是为了拿到总数
        });

        if (
          initialResponse.data &&
          initialResponse.data.status === 'success' &&
          initialResponse.data.data
        ) {
          // 更新总数信息
          favoritePageInfo.totalCount =
            initialResponse.data.data.total || videoInfo.total_videos || 0;
          favoritePageInfo.totalPage = Math.ceil(favoritePageInfo.totalCount / 40);

          console.log('收藏夹总视频数:', favoritePageInfo.totalCount);
          console.log('总页数:', favoritePageInfo.totalPage);

          downloadLogs.push(
            `INFO 收藏夹共有 ${favoritePageInfo.totalCount} 个视频，开始获取视频信息`
          );
        }
      } catch (error) {
        console.error('获取收藏夹基本信息失败:', error);
      }

      // 如果仍然没有总数信息，使用props中的值
      if (!favoritePageInfo.totalCount) {
        favoritePageInfo.totalCount = videoInfo.total_videos || 0;
        favoritePageInfo.totalPage = Math.ceil(favoritePageInfo.totalCount / 40);
      }

      let allVideos = [];
      let page = 1;
      let maxPages = Math.min(favoritePageInfo.totalPage || 5, 10); // 最多获取10页，避免过多请求
      let hasMore = page <= maxPages;

      // 如果视频总数超过200个，提示用户
      if (favoritePageInfo.totalCount > 200) {
        downloadLogs.push(
          `WARN 收藏夹视频数量较多(${favoritePageInfo.totalCount}个)，将只预加载部分视频信息`
        );
        downloadLogs.push('INFO 下载过程中会自动更新视频信息');
      }

      while (hasMore) {
        try {
          downloadLogs.push(`INFO 正在获取第${page}页视频信息...`);

          const response = await getFavoriteContents({
            media_id: videoInfo.fid,
            pn: page,
            ps: 40 // 每页40条
          });

          if (response.data && response.data.status === 'success' && response.data.data) {
            const data = response.data.data;

            // 更新总视频数，避免后续请求
            if (page === 1 && data.total) {
              favoritePageInfo.totalCount = data.total;
              favoritePageInfo.totalPage = Math.ceil(data.total / (data.pagesize || 40));
            }

            if (data.medias && Array.isArray(data.medias)) {
              // 合并结果
              const newVideos = data.medias.map((item) => ({
                title: item.title || '',
                cover: item.cover || '',
                bvid: item.bvid || '',
                cid: item.cid || 0,
                author: item.upper?.name || '',
                avid: item.id || 0
              }));

              allVideos = allVideos.concat(newVideos);

              // 更新日志，显示当前进度
              downloadLogs.push(
                `INFO 已获取 ${allVideos.length}/${favoritePageInfo.totalCount} 个视频信息`
              );
            }

            // 判断是否还有更多页
            page++;
            hasMore = page <= maxPages && page <= favoritePageInfo.totalPage;

            // 大型收藏夹时，避免请求过多页面
            if (page > 5 && favoritePageInfo.totalCount > 200) {
              downloadLogs.push(`INFO 已获取前${page - 1}页视频信息，剩余信息将在下载过程中更新`);
              hasMore = false;
            }

            // 休眠一段时间，避免触发API限制
            if (hasMore) {
              await new Promise((resolve) => setTimeout(resolve, 500));
            }
          } else {
            downloadLogs.push('ERROR 获取收藏夹内容失败，将使用实时日志更新视频信息');
            hasMore = false;
          }
        } catch (error) {
          console.error(`获取收藏夹内容第${page}页失败:`, error);
          downloadLogs.push(`ERROR 获取第${page}页内容失败，可能触发了API限制`);
          hasMore = false;
        }
      }

      favoriteVideos = allVideos;

      if (allVideos.length < favoritePageInfo.totalCount) {
        downloadLogs.push(
          `INFO 已预加载 ${allVideos.length}/${favoritePageInfo.totalCount} 个视频信息，剩余视频将在下载过程中更新`
        );
      } else {
        downloadLogs.push(`INFO 收藏夹内容获取完成，共 ${allVideos.length} 个视频`);
      }
    } catch (error) {
      console.error('加载收藏夹内容失败:', error);
      downloadLogs.push('ERROR 获取收藏夹内容失败，将使用实时日志更新视频信息');
    } finally {
      _loadingFavorites = false;
    }
  };

  // 监听日志变化，提取视频顺序索引
  const watch0Source = () => downloadLogs;
  let watch0Ready = false;
  $effect(() => {
    const watch0Next = watch0Source();
    trackDeep(watch0Next);
    if (!watch0Ready) {
      watch0Ready = true;
      return;
    }
    untrack(() =>
      (async (logs) => {
        if (!logs || logs.length === 0) return;

        // 获取最新的日志信息
        const latestLog = logs[logs.length - 1];
        console.log('处理新日志:', latestLog);

        // 检查是否是下载完成信息
        if (latestLog === '下载完成') {
          console.log('收藏夹下载全部完成');
          // 确保显示最后一个视频
          if (isFavoriteFolder && favoriteVideos.length > 0) {
            favoriteVideoIndex = favoriteVideos.length - 1;
            const lastVideo = favoriteVideos[favoriteVideoIndex];
            currentVideoTitle = lastVideo.title;
            currentVideoCover = lastVideo.cover || '';
          }
          return;
        }

        // 检查是否为视频序号信息 [n/total]
        const indexMatch = latestLog.match(/\[(\d+)\/(\d+)\]/);
        if (indexMatch) {
          const index = parseInt(indexMatch[1], 10) - 1; // 索引从0开始
          const total = parseInt(indexMatch[2], 10);
          console.log(`检测到视频索引: ${index + 1}/${total}`);

          // 提取完整的视频标题
          const titleMatch = latestLog.match(/\[(\d+)\/(\d+)\]\s+(.+)/);
          if (titleMatch) {
            const videoTitle = titleMatch[3].trim();
            console.log('检测到视频标题:', videoTitle);
            currentVideoTitle = videoTitle;

            // 更新索引和封面
            if (isFavoriteFolder && favoriteVideos.length > 0) {
              if (index >= 0 && index < favoriteVideos.length) {
                favoriteVideoIndex = index;
                const videoInfo = favoriteVideos[index];
                if (videoInfo && videoInfo.cover) {
                  currentVideoCover = videoInfo.cover;
                }
              }
            } else {
              // 搜索封面
              trySearchCover(videoTitle);
            }
          }
          return;
        }

        // 检查是否为"开始处理视频"
        const processingMatch = latestLog.match(/INFO\s+开始处理视频\s+(.+)/);
        if (processingMatch) {
          const videoTitle = processingMatch[1].trim();
          console.log('检测到开始处理视频:', videoTitle);

          // 更新当前视频标题
          currentVideoTitle = videoTitle;

          // 查找匹配的视频
          if (isFavoriteFolder && favoriteVideos.length > 0) {
            const videoIndex = favoriteVideos.findIndex((v) => v.title === videoTitle);
            if (videoIndex >= 0) {
              favoriteVideoIndex = videoIndex;
              const videoInfo = favoriteVideos[videoIndex];
              if (videoInfo && videoInfo.cover) {
                currentVideoCover = videoInfo.cover;
              }
            } else {
              // 没找到匹配的视频，尝试搜索封面
              trySearchCover(videoTitle);
            }
          } else {
            // 没有预加载数据，搜索封面
            trySearchCover(videoTitle);
          }
          return;
        }

        // 检查是否为"合并完成"
        if (latestLog.includes('INFO 合并完成！')) {
          console.log('检测到视频合并完成');

          // 预测下一个视频
          const nextIndex = favoriteVideoIndex + 1;
          if (isFavoriteFolder && favoriteVideos.length > 0 && nextIndex < favoriteVideos.length) {
            // 等待短暂时间，看是否会有新的视频标题出现
            setTimeout(() => {
              // 再次检查最新的几条日志
              const recentLogs = downloadLogs.slice(-5).join('\n');
              // 如果没有新的视频标题信息，则主动切换到下一个视频
              if (!recentLogs.includes('[') || !recentLogs.includes('/')) {
                console.log(
                  `准备切换到下一个视频, 索引: ${nextIndex + 1}/${favoriteVideos.length}`
                );
                favoriteVideoIndex = nextIndex;
                const nextVideo = favoriteVideos[nextIndex];
                if (nextVideo) {
                  currentVideoTitle = nextVideo.title;
                  currentVideoCover = nextVideo.cover || videoInfo.cover;
                }
              }
            }, 300);
          }
          return;
        }

        // 检查是否为"下载完成！"
        if (latestLog.includes('INFO 下载完成！')) {
          console.log('检测到视频下载完成');
          // 这里不做处理，等待"合并完成"的消息
          return;
        }
      })(watch0Next)
    );
  });

  // 辅助函数：尝试搜索视频封面
  const trySearchCover = async (videoTitle) => {
    if (!videoTitle) return;

    // 此函数不再实际执行搜索操作，只记录日志
    console.log('UP主投稿模式-图片加载失败，使用原始封面:', currentVideoCover);
  };

  // 监听 show 变化
  const watch1Source = () => show;
  let watch1Prev;
  let watch1Ready = false;
  $effect(() => {
    const watch1Next = watch1Source();
    if (!watch1Ready) {
      watch1Ready = true;
      watch1Prev = watch1Next;
      return;
    }
    if (Object.is(watch1Next, watch1Prev)) return;
    watch1Prev = watch1Next;
    untrack(() =>
      (async (isVisible) => {
        if (isVisible) {
          // 输出调试信息
          console.log(
            'DownloadDialog 弹窗打开，接收到的视频信息:',
            JSON.stringify(videoInfo, null, 2)
          );

          // 初始化
          currentVideoTitle = videoInfo.title;
          currentVideoCover = videoInfo.pic || videoInfo.cover;
          currentVideoAuthor = videoInfo.author || '';
          currentVideoBvid = videoInfo.bvid || '';
          console.log('设置封面图片路径:', currentVideoCover);
          _videoTitles = [];
          favoriteVideoIndex = -1;
          favoriteVideos = [];

          // 重置下载选项
          streamOptions = [{ label: '自动选择最佳画质', value: null }];
          selectedStreamId = null;
          audioOptions = [{ label: '自动（最高码率）', value: null }];
          selectedAudioId = null;
          videoPages = [];
          selectedPage = 0;
          danmaku = false;
          subtitle = false;

          // 获取视频流信息
          if (
            videoInfo.bvid &&
            !videoInfo.is_user_videos &&
            !videoInfo.is_collection_download &&
            !isBatchDownload &&
            !isFavoriteFolder
          ) {
            try {
              const url = `https://www.bilibili.com/video/${videoInfo.bvid}`;
              const response = await getVideoInfo({ url });
              if (response.data && response.data.status === 'success' && response.data.data) {
                const data = response.data.data;
                if (data.streams && data.streams.length > 0) {
                  streamOptions = [
                    { label: '自动选择最佳画质', value: null },
                    ...data.streams.map((s) => ({
                      label: s.quality,
                      value: s.id,
                      codec: s.codec
                    }))
                  ];
                }
                if (data.audio_streams && data.audio_streams.length > 0) {
                  audioOptions = [
                    { label: '自动（最高码率）', value: null },
                    ...data.audio_streams.map((s) => ({
                      label: s.quality,
                      value: s.id
                    }))
                  ];
                }
                videoPages = Array.isArray(data.pages) ? data.pages : [];
                if (data.title) currentVideoTitle = data.title;
              }
            } catch (error) {
              console.error('获取视频流信息失败:', error);
            }
          }

          // 如果是收藏夹，预加载收藏夹内容
          if (isFavoriteFolder && videoInfo.fid) {
            await preloadFavoriteVideos();
          }

          // 在弹窗打开时检查 FFmpeg
          checkFFmpegStatus();

          // 根据传入的默认开关设置仅下载音频
          if (defaultOnlyAudio) {
            onlyAudio = true;
          }
        }
      })(watch1Next)
    );
  });

  // 重置状态
  const resetState = () => {
    downloadStarted = false;
    isDownloading = false;
    downloadError = false;
    downloadCanceled = false;
    downloadLogs = [];
    progressPercent = 0;
    progressSpeedBps = 0;
    progressKind = '';
    currentVideoTitle = videoInfo.title;
    currentVideoCover = videoInfo.pic || videoInfo.cover;
    currentVideoAuthor = videoInfo.author || '';
    currentVideoBvid = videoInfo.bvid || '';
    _videoTitles = [];
    favoriteVideoIndex = -1;
    favoriteVideos = [];

    // 重置下载选项
    streamOptions = [{ label: '自动选择最佳画质', value: null }];
    selectedStreamId = null;
    audioOptions = [{ label: '自动（最高码率）', value: null }];
    selectedAudioId = null;
    videoPages = [];
    selectedPage = 0;
    danmaku = false;
    subtitle = false;

    // 释放可能仍在读取的下载流
    abortController?.abort();
    abortController = null;
  };

  // 显示下载完成通知
  const showDownloadCompleteNotify = () => {
    showNotify({
      type: 'success',
      message: '下载已完成',
      position: 'top',
      duration: 2000,
      teleport: '.notification-container'
    });
  };

  // 组装五个下载分支共用的选项
  const buildDownloadOptions = (extra = {}) => {
    const stream = streamOptions.find((o) => o.value !== null && o.value === selectedStreamId);
    const allPages = selectedPage === 'all';
    return {
      ...extra,
      signal: abortController?.signal,
      download_cover: downloadCover,
      only_audio: onlyAudio,
      video_quality: stream ? stream.value : 0,
      video_codec: stream ? stream.codec : '',
      audio_quality: selectedAudioId ?? 0,
      page: allPages ? 0 : Number(selectedPage) || 0,
      batch: allPages,
      danmaku: danmaku,
      subtitle: subtitle
    };
  };

  // 开始下载
  const startDownload = async () => {
    try {
      // 如果 FFmpeg 未安装，显示错误提示
      if (ffmpegStatus && !ffmpegStatus.installed) {
        downloadLogs.push('ERROR: FFmpeg 未安装，请先安装 FFmpeg');
        downloadError = true;
        return;
      }

      // 重置状态
      downloadStarted = true;
      isDownloading = true;
      downloadError = false;
      downloadCanceled = false;
      downloadLogs = [];
      progressPercent = 0;
      progressSpeedBps = 0;
      progressKind = '';
      abortController?.abort();
      abortController = new AbortController();

      // 首次显示正在使用预加载的视频
      if (isFavoriteFolder && favoriteVideos.length > 0) {
        downloadLogs.push(`INFO 将使用预加载的 ${favoriteVideos.length} 个视频信息进行下载`);

        // 立即设置第一个视频的信息
        favoriteVideoIndex = 0;
        const firstVideo = favoriteVideos[0];
        if (firstVideo) {
          currentVideoTitle = firstVideo.title;
          currentVideoCover = firstVideo.cover || videoInfo.cover;
        }
      } else {
        // 设置当前视频信息
        currentVideoTitle = videoInfo.title;
        currentVideoCover = videoInfo.pic || videoInfo.cover;
      }

      // 检查是否是用户视频下载请求
      if (videoInfo.is_user_videos) {
        // 使用传入的UP主视频列表
        if (upUserVideos && upUserVideos.length > 0) {
          console.log('使用预加载的UP主视频列表:', upUserVideos.length);
          favoriteVideos = upUserVideos.map((video) => ({
            title: video.title || '',
            cover: video.pic || '',
            bvid: video.bvid || '',
            author: video.author || ''
          }));
        }

        // 发起用户视频下载请求并处理实时消息
        await downloadUserVideos(
          buildDownloadOptions({ user_id: videoInfo.user_id }),
          (content) => {
            console.log('收到用户视频下载消息:', content);
            addLog(content);

            // 检查是否为视频标题信息 [n/5] 视频标题
            const upVideoTitleMatch = content.match(/\[(\d+)\/(\d+)\]\s+(.+)/);
            if (upVideoTitleMatch) {
              const index = parseInt(upVideoTitleMatch[1], 10) - 1; // 索引从0开始
              const total = parseInt(upVideoTitleMatch[2], 10);
              const videoTitle = upVideoTitleMatch[3].trim();
              console.log('检测到UP主视频标题:', videoTitle, `${index + 1}/${total}`);
              currentVideoTitle = videoTitle;

              // 尝试从预加载的视频列表中找到匹配的视频以获取封面
              if (favoriteVideos.length > 0) {
                // 尝试使用索引直接获取
                if (index >= 0 && index < favoriteVideos.length) {
                  const matchedVideo = favoriteVideos[index];
                  if (matchedVideo && matchedVideo.cover) {
                    console.log('找到匹配视频:', matchedVideo.title);
                    console.log('更新视频封面:', matchedVideo.cover);
                    currentVideoCover = matchedVideo.cover;
                    favoriteVideoIndex = index;
                  }
                } else {
                  // 如果索引无效，尝试通过标题匹配
                  const videoByTitle = favoriteVideos.find((v) => v.title === videoTitle);
                  if (videoByTitle && videoByTitle.cover) {
                    console.log('通过标题找到匹配视频:', videoByTitle.title);
                    console.log('更新视频封面:', videoByTitle.cover);
                    currentVideoCover = videoByTitle.cover;
                    favoriteVideoIndex = favoriteVideos.indexOf(videoByTitle);
                  }
                }
              }
            }

            // 检查是否为"开始处理视频"
            const processingMatch = content.match(/INFO\s+开始处理视频\s+(.+)/);
            if (processingMatch) {
              const videoTitle = processingMatch[1].trim();
              console.log('检测到开始处理UP主视频:', videoTitle);
              currentVideoTitle = videoTitle;

              // 尝试从预加载的视频列表中找到匹配的视频以获取封面
              if (favoriteVideos.length > 0) {
                const videoByTitle = favoriteVideos.find((v) => v.title === videoTitle);
                if (videoByTitle && videoByTitle.cover) {
                  console.log('根据处理信息找到匹配视频:', videoByTitle.title);
                  console.log('更新视频封面:', videoByTitle.cover);
                  currentVideoCover = videoByTitle.cover;
                  favoriteVideoIndex = favoriteVideos.indexOf(videoByTitle);
                }
              }
            }

            // 自动滚动到底部
            void tick().then(() => {
              scrollToBottom();
            });
          },
          handleDownloadEvent
        );
      }
      // 检查是否是收藏夹下载请求
      else if (videoInfo.is_favorite_folder) {
        // 发起收藏夹下载请求并处理实时消息
        await downloadFavorites(
          buildDownloadOptions({
            user_id: videoInfo.user_id,
            fid: videoInfo.fid
          }),
          (content) => {
            console.log('收到收藏夹下载消息:', content);
            addLog(content);

            // 自动滚动到底部
            void tick().then(() => {
              scrollToBottom();
            });
          },
          handleDownloadEvent
        );
      } else if (isBatchDownload && batchVideos.length > 0) {
        // 批量下载多个视频
        downloadLogs.push(`INFO 开始批量下载，共 ${batchVideos.length} 个视频`);

        // 设置初始视频信息
        if (batchVideos.length > 0 && currentVideoIndex < batchVideos.length) {
          const currentVideo = batchVideos[currentVideoIndex];
          currentVideoTitle = currentVideo.title || currentVideo.bvid;
          currentVideoCover = currentVideo.cover || videoInfo.cover;
          currentVideoAuthor = currentVideo.author || videoInfo.author || '';
          currentVideoBvid = currentVideo.bvid || videoInfo.bvid || '';
        }

        // 发起批量下载请求
        await batchDownloadVideos(
          buildDownloadOptions({ videos: batchVideos }),
          (content) => {
            console.log('收到批量下载消息:', content);
            addLog(content);

            // 检查是否包含当前下载的视频信息
            const currentVideoMatch = content.match(/正在下载第\s+(\d+)\/(\d+)\s+个视频:\s+(.+)/);
            if (currentVideoMatch) {
              const index = parseInt(currentVideoMatch[1], 10) - 1;
              const total = parseInt(currentVideoMatch[2], 10);
              const title = currentVideoMatch[3].trim();

              console.log(`正在下载第 ${index + 1}/${total} 个视频: ${title}`);

              // 更新当前视频信息
              if (index >= 0 && index < batchVideos.length) {
                favoriteVideoIndex = index;
                currentVideoTitle = title;
                const video = batchVideos[index];
                if (video) {
                  if (video.cover) {
                    currentVideoCover = video.cover;
                  }
                  if (video.author) {
                    currentVideoAuthor = video.author;
                  }
                  if (video.bvid) {
                    currentVideoBvid = video.bvid;
                  }
                }
                // 通知父组件当前视频索引已更新
                onUpdateCurrentVideoIndex?.(index);
              }
            }

            // 自动滚动到底部
            void tick().then(() => {
              scrollToBottom();
            });
          },
          handleDownloadEvent
        );
      } else if (videoInfo.is_collection_download) {
        // 合集下载
        console.log('开始合集下载:', videoInfo);

        await downloadCollection(
          buildDownloadOptions({
            url: videoInfo.original_url,
            cid: videoInfo.cid
          }),
          (content) => {
            console.log('收到合集下载消息:', content);
            addLog(content);

            // 自动滚动到底部
            void tick().then(() => {
              scrollToBottom();
            });
          },
          handleDownloadEvent
        );
      } else {
        // 发起单个视频下载请求并处理实时消息
        await downloadVideo(videoInfo.bvid, buildDownloadOptions(), {
          onMessage: (content) => {
            console.log('收到消息:', content);
            addLog(content);

            // 自动滚动到底部
            void tick().then(() => {
              scrollToBottom();
            });
          },
          onEvent: handleDownloadEvent
        });
      }
    } catch (error) {
      // AbortError 来自取消或 done 后主动断流，状态已在对应处理里复位
      if (error?.name === 'AbortError') {
        isDownloading = false;
        return;
      }
      console.error('下载失败:', error);
      downloadError = true;
      isDownloading = false;
      const errorLines = String(error?.message || error).split('\n');
      for (const line of errorLines) {
        downloadLogs.push(`ERROR: ${line}`);
      }
    } finally {
      isDownloading = false;
    }
  };

  // 滚动到底部的优化实现
  const scrollToBottom = () => {
    if (logContainer) {
      logContainer.scrollTop = logContainer.scrollHeight;
    }
  };

  // 监听日志变化
  const watch2Source = () => downloadLogs.length;
  let watch2Prev;
  let watch2Ready = false;
  $effect(() => {
    const watch2Next = watch2Source();
    if (!watch2Ready) {
      watch2Ready = true;
      watch2Prev = watch2Next;
      return;
    }
    if (Object.is(watch2Next, watch2Prev)) return;
    watch2Prev = watch2Next;
    untrack(() =>
      (() => {
        void tick().then(() => {
          scrollToBottom();
        });
      })()
    );
  });

  // 处理关闭弹窗
  const handleClose = async () => {
    if (isDownloading) {
      const confirmed = await confirmDialog({
        title: '取消下载并关闭？',
        message: '下载正在进行中，关闭窗口将取消当前下载任务。',
        danger: true,
        confirmText: '关闭下载'
      });
      if (!confirmed) {
        return;
      }
    }

    // 如果下载已完成且没有错误，触发下载完成事件
    if (downloadStarted && !isDownloading && !downloadError && !downloadCanceled) {
      onDownloadComplete?.();
    }

    onUpdateShow?.(false);
    // 重置状态
    resetState();
  };

  // 监听show变化
  const watch3Source = () => show;
  let watch3Prev;
  let watch3Ready = false;
  $effect(() => {
    const watch3Next = watch3Source();
    if (!watch3Ready) {
      watch3Ready = true;
      watch3Prev = watch3Next;
      return;
    }
    if (Object.is(watch3Next, watch3Prev)) return;
    watch3Prev = watch3Next;
    untrack(() =>
      ((newVal) => {
        if (!newVal) {
          handleClose();
        } else {
          // 在弹窗打开时检查 FFmpeg
          checkFFmpegStatus();
          // 初始化当前视频标题和封面
          currentVideoTitle = videoInfo.title;
          currentVideoCover = videoInfo.pic || videoInfo.cover;
        }
      })(watch3Next)
    );
  });

  // 组件卸载时清理
  onDestroy(() => {
    // 重置状态
    resetState();
  });
</script>

<div class="notification-container fixed top-0 right-0 left-0 z-[999999]"></div>
{#if show}
  <div class="fixed inset-0 z-[9999] flex items-center justify-center">
    <div
      class="fixed inset-0 bg-black/60"
      onclick={(e, ...rest) => {
        handleClose(e, ...rest);
      }}
    ></div>
    <div
      class="relative z-10 flex h-auto w-full flex-col overflow-hidden rounded-none bg-white shadow-xl md:max-h-[80vh] md:w-[480px] md:rounded-lg dark:bg-gray-800"
    >
      <button
        class="absolute top-4 right-4 z-20 rounded-full p-1 text-gray-400 transition-colors hover:bg-gray-100 hover:text-gray-500 dark:hover:bg-gray-700 dark:hover:text-gray-300"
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
      <div
        class="flex items-center justify-between space-x-2 border-b border-gray-200 bg-gray-50 px-3 py-2 md:px-6 dark:border-gray-700 dark:bg-gray-800"
      >
        <div class="flex flex-shrink-0 items-center space-x-2 md:space-x-3">
          <div
            class="flex h-5 w-5 items-center justify-center text-lg font-bold text-accent md:h-6 md:w-6"
          >
            👾
          </div>
          <div class="flex flex-col">
            <p class="text-[0.625rem] text-gray-700 md:text-xs dark:text-gray-300">
              下载功能基于 <a
                class="font-medium text-accent hover:text-accent/80"
                href="https://github.com/Felix2yu/liuying-engine"
                target="_blank"
              >
                liuying-engine
              </a>
            </p>
          </div>
        </div>
        {#if ffmpegStatus}
          <div class="ml-1 min-w-0 flex-shrink">
            {#if ffmpegStatus.installed}
              <span
                class="inline-flex items-center space-x-1 rounded bg-green-50 px-2 py-0.5 text-[0.625rem] text-green-700 md:text-xs dark:bg-green-900/30 dark:text-green-400"
              >
                <span>FFmpeg</span><span>✓</span>
              </span>
            {:else}
              <a
                class="inline-flex items-center space-x-1 rounded bg-red-50 px-2 py-0.5 text-[0.625rem] text-red-700 hover:underline md:text-xs dark:bg-red-900/30 dark:text-red-400"
                href="https://ffmpeg.org/download.html"
                target="_blank"
              >
                <span>FFmpeg</span><span>✗</span>
              </a>
            {/if}
          </div>
        {/if}
      </div>
      <div class="flex-1 overflow-y-auto">
        <div class="px-3 pt-3 pb-4 md:px-6">
          <div class="mb-2">
            <h3 class="text-base font-semibold text-gray-900 md:text-lg dark:text-gray-100">
              {getDownloadTitle()}
            </h3>
            {#if downloadStarted}
              <p
                class="line-clamp-2 text-xs text-gray-500 md:line-clamp-none md:text-sm dark:text-gray-400"
              >
                {isDownloading
                  ? '正在下载：'
                  : downloadError
                    ? '下载出错：'
                    : downloadCanceled
                      ? '已取消：'
                      : '下载完成：'}
                {currentVideoTitle}
              </p>
            {:else}
              <p
                class="line-clamp-2 text-xs text-gray-500 md:line-clamp-none md:text-sm dark:text-gray-400"
              >
                {videoInfo.title}
              </p>
            {/if}{#if isFavoriteFolder}
              <p class="mt-0.5 text-[0.625rem] text-gray-500 md:mt-1 md:text-sm dark:text-gray-400">
                共 {favoritePageInfo.totalCount || videoInfo.total_videos || favoriteVideos.length} 个视频，当前进度：{favoriteVideoIndex +
                  1}/{favoritePageInfo.totalCount ||
                  videoInfo.total_videos ||
                  favoriteVideos.length}
              </p>
            {/if}{#if isBatchDownload}
              <p class="mt-0.5 text-[0.625rem] text-gray-500 md:mt-1 md:text-sm dark:text-gray-400">
                共 {batchVideos.length} 个视频，当前进度：{currentVideoIndex +
                  1}/{batchVideos.length}
              </p>
            {/if}
          </div>
          <div
            class="mb-3 rounded-lg border border-gray-200 bg-white p-3 shadow-sm md:mb-4 md:p-4 dark:border-gray-700 dark:bg-gray-800"
          >
            <div class="mb-3 h-32 w-full overflow-hidden rounded-md bg-black md:h-40 md:rounded-lg">
              <img
                class="h-full w-full object-cover transition-transform hover:scale-105"
                src={normalizeImageUrl(currentVideoCover)}
                alt={currentVideoTitle}
              />
            </div>
            <div class="space-y-1">
              {#if !isFavoriteFolder}
                <p class="truncate text-[0.625rem] text-gray-500 md:text-xs dark:text-gray-400">
                  UP主：{isBatchDownload ? currentVideoAuthor : videoInfo.author || '未知'}
                </p>
              {/if}{#if !isFavoriteFolder}
                <p class="truncate text-[0.625rem] text-gray-500 md:text-xs dark:text-gray-400">
                  BV号：{isBatchDownload ? currentVideoBvid : videoInfo.bvid || '未知'}
                </p>
              {/if}
            </div>
          </div>
          <div class="mb-2 flex flex-wrap items-center gap-2 md:gap-3">
            <label class="flex cursor-pointer items-center space-x-1.5 select-none md:space-x-2">
              <input
                class="h-3.5 w-3.5 rounded border-gray-300 text-accent focus:ring-accent md:h-4 md:w-4"
                bind:checked={onlyAudio}
                type="checkbox"
              /><span class="text-[0.625rem] text-gray-700 md:text-xs dark:text-gray-300">
                仅下载音频
              </span>
            </label><label
              class="flex cursor-pointer items-center space-x-1.5 select-none md:space-x-2"
            >
              <input
                class="h-3.5 w-3.5 rounded border-gray-300 text-accent focus:ring-accent md:h-4 md:w-4"
                bind:checked={downloadCover}
                type="checkbox"
              /><span class="text-[0.625rem] text-gray-700 md:text-xs dark:text-gray-300">
                封面
              </span>
            </label><label
              class="flex cursor-pointer items-center space-x-1.5 select-none md:space-x-2"
            >
              <input
                class="h-3.5 w-3.5 rounded border-gray-300 text-accent focus:ring-accent md:h-4 md:w-4"
                bind:checked={danmaku}
                type="checkbox"
              /><span class="text-[0.625rem] text-gray-700 md:text-xs dark:text-gray-300">
                弹幕
              </span>
            </label><label
              class="flex cursor-pointer items-center space-x-1.5 select-none md:space-x-2"
            >
              <input
                class="h-3.5 w-3.5 rounded border-gray-300 text-accent focus:ring-accent md:h-4 md:w-4"
                bind:checked={subtitle}
                type="checkbox"
              /><span class="text-[0.625rem] text-gray-700 md:text-xs dark:text-gray-300">
                字幕
              </span>
            </label>{#if !onlyAudio && streamOptions.length > 1}
              <div class="min-w-[150px] flex-1">
                <select
                  class="w-full rounded border border-gray-300 bg-white px-2 py-1 text-[0.625rem] text-gray-700 focus:ring-1 focus:ring-accent focus:outline-none md:text-xs dark:border-gray-600 dark:bg-gray-700 dark:text-gray-300"
                  bind:value={selectedStreamId}
                >
                  {#each streamOptions as opt (String(opt.value))}
                    <option value={opt.value}>{opt.label}</option>
                  {/each}
                </select>
              </div>
            {/if}{#if audioOptions.length > 1}
              <div class="min-w-[150px] flex-1">
                <select
                  class="w-full rounded border border-gray-300 bg-white px-2 py-1 text-[0.625rem] text-gray-700 focus:ring-1 focus:ring-accent focus:outline-none md:text-xs dark:border-gray-600 dark:bg-gray-700 dark:text-gray-300"
                  bind:value={selectedAudioId}
                >
                  {#each audioOptions as opt (String(opt.value))}
                    <option value={opt.value}>{opt.label}</option>
                  {/each}
                </select>
              </div>
            {/if}{#if videoPages.length > 1}
              <div class="min-w-[150px] flex-1">
                <select
                  class="w-full rounded border border-gray-300 bg-white px-2 py-1 text-[0.625rem] text-gray-700 focus:ring-1 focus:ring-accent focus:outline-none md:text-xs dark:border-gray-600 dark:bg-gray-700 dark:text-gray-300"
                  bind:value={selectedPage}
                >
                  <option value={0}>默认（第 1 P）</option><option value="all">
                    全部 P
                  </option>{#each videoPages as p (p.page)}
                    <option value={p.page}>
                      P{p.page}
                      {p.part}（{formatPageDuration(p.duration)}）
                    </option>
                  {/each}
                </select>
              </div>
            {/if}
          </div>
          {#if downloadStarted && isDownloading}
            <div class="mb-2 flex items-center gap-2">
              <VantProgress
                class="min-w-0 flex-1"
                percentage={progressPercent}
                showPivot={false}
                strokeWidth="4"
                color="var(--accent)"
              /><span
                class="flex-shrink-0 text-[0.625rem] text-gray-500 md:text-xs dark:text-gray-400"
              >
                {progressKindLabel} · {progressSpeedText}
              </span>
            </div>
          {/if}{#if downloadStarted}
            <div
              class="h-[80px] w-full overflow-y-auto rounded-lg border border-gray-200 bg-gray-50 p-2 pb-0 font-mono text-[0.625rem] md:text-[0.6875rem] dark:border-gray-700 dark:bg-gray-900"
              bind:this={logContainer}
            >
              {#each downloadLogs as log, index (index)}
                <div
                  class={toClass('py-0.5 leading-5 break-all whitespace-pre last:pb-0', {
                    'text-gray-600 dark:text-gray-300':
                      !log.includes('ERROR') && !log.includes('下载完成') && !log.includes('WARN'),
                    'text-red-500 dark:text-red-400': log.includes('ERROR'),
                    'text-green-500 dark:text-green-400': log.includes('下载完成'),
                    'text-yellow-500 dark:text-yellow-400': log.includes('WARN')
                  })}
                >
                  {log}
                </div>
              {/each}
            </div>
          {/if}
        </div>
      </div>
      <div
        class="flex items-center justify-between border-t border-gray-200 bg-gray-50 px-3 py-2 md:px-6 dark:border-gray-700 dark:bg-gray-800"
      >
        <div
          class={toClass('text-[0.625rem] font-medium md:text-xs', {
            'text-gray-500 dark:text-gray-400': !downloadStarted,
            'text-red-500 dark:text-red-400': downloadError,
            'text-green-500 dark:text-green-400':
              !isDownloading && downloadStarted && !downloadError,
            'text-accent': isDownloading
          })}
        >
          {downloadStatus}
        </div>
        <div class="flex space-x-3">
          {#if isDownloading}
            <button
              class="rounded-md border border-red-300 bg-white px-3 py-1.5 text-xs font-medium text-red-600 transition-colors hover:bg-red-50 dark:border-red-700 dark:bg-gray-700 dark:text-red-400 dark:hover:bg-red-900/30"
              onclick={(e, ...rest) => {
                cancelDownload(e, ...rest);
              }}
            >
              取消下载
            </button>
          {/if}<button
            class="rounded-md border border-gray-300 bg-white px-3 py-1.5 text-xs font-medium text-gray-700 transition-colors hover:bg-gray-50 dark:border-gray-600 dark:bg-gray-700 dark:text-gray-300 dark:hover:bg-gray-600"
            disabled={isDownloading}
            onclick={(e, ...rest) => {
              handleClose(e, ...rest);
            }}
          >
            {isDownloading ? '下载中...' : '关闭'}
          </button>{#if !downloadStarted || downloadError || downloadCanceled}
            <button
              class="rounded-md bg-accent px-3 py-1.5 text-xs font-medium text-white transition-colors hover:bg-accent/90 disabled:opacity-50"
              disabled={isDownloading}
              onclick={(e, ...rest) => {
                startDownload(e, ...rest);
              }}
            >
              {downloadError ? '重试' : '开始下载'}
            </button>
          {/if}
        </div>
      </div>
    </div>
  </div>
{/if}

<style>
  /* 当弹窗显示时禁用页面滚动 */
  :global(body) {
    overflow: hidden;
  }
</style>
