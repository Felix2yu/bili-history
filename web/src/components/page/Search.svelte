<script>
  import { onMount, untrack } from 'svelte';
  import { searchBiliHistory2024 } from '~/utils/api';
  import SearchBar from '../SearchBar.svelte';
  import VideoRecord from '../VideoRecord.svelte';
  import Pagination from '../Pagination.svelte';
  import { goto } from '$app/navigation';
  import { page as routePage } from '$app/state';
  // 获取路由参数

  // 状态变量
  let records = $state([]);
  let page = $state(1);
  let size = $state(30);
  let totalPages = $state(0);
  let totalResults = $state(0);
  let remarkData = $state({}); // 存储备注数据

  const collectRemarks = (list) => {
    const map = {};
    for (const record of list) {
      if (!record?.bvid || !record.remark) continue;
      map[`${record.bvid}_${record.view_at}`] = {
        bvid: record.bvid,
        view_at: record.view_at,
        remark: record.remark,
        remark_time: record.remark_time
      };
    }
    return map;
  };

  // 搜索相关变量
  let keyword = $state(''); // 初始化为空字符串
  let searchType = $state('all'); // 默认为全部搜索

  // 处理搜索
  const handleSearch = ({ keyword: searchKeyword, type }) => {
    console.log('Search - 收到搜索事件:', { searchKeyword, type });
    if (searchKeyword.trim()) {
      keyword = searchKeyword.trim();
      searchType = type;
      page = 1;
      goto(`/search/${encodeURIComponent(searchKeyword.trim())}?type=${type}`);
      fetchSearchResults();
    }
  };

  // 处理页码变化
  const handlePageChange = async (newPage) => {
    if (newPage !== page) {
      page = newPage;
      // 清空当前记录，避免显示旧数据
      records = [];
      // 更新路由
      if (newPage === 1) {
        await goto(`/search/${encodeURIComponent(keyword)}?type=${searchType}`);
      } else {
        await goto(`/search/${encodeURIComponent(keyword)}/page/${newPage}?type=${searchType}`);
      }
      await fetchSearchResults();
    }
  };

  // 获取搜索结果
  const fetchSearchResults = async () => {
    try {
      // 从localStorage获取是否使用本地图片源的设置（仅客户端）
      const useLocalImages = localStorage.getItem('useLocalImages') === 'true';

      const response = await searchBiliHistory2024(
        keyword, // search
        searchType, // searchType
        page, // page
        size, // size
        useLocalImages // 使用本地图片源
      );

      if (response.data.status === 'success') {
        records = response.data.data.records;
        totalPages = Math.ceil(response.data.data.total / size);
        totalResults = response.data.data.total;

        // 备注已在列表响应里（records 含 remark / remark_time），无需再请求
        remarkData = collectRemarks(records);
      }
    } catch (error) {
      console.error('搜索失败:', error);
    }
  };

  // 从路由参数初始化搜索状态
  const initialKeyword = Array.isArray(routePage.params.keyword)
    ? routePage.params.keyword[0]
    : String(routePage.params.keyword || '');
  const initialPage = Number(routePage.params.pageNumber || 1);

  // 初始化组件状态
  keyword = initialKeyword;
  page = initialPage;

  // 初始加载数据（如果存在关键词）
  if (initialKeyword) {
    fetchSearchResults();
  }

  // 处理备注更新
  const handleRemarkUpdate = (data) => {
    const key = `${data.bvid}_${data.view_at}`;
    remarkData[key] = {
      bvid: data.bvid,
      view_at: data.view_at,
      remark: data.remark,
      remark_time: data.remark_time
    };
  };

  // 监听 keyword 变化
  const watch0Source = () => routePage.params.keyword;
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
      ((newKeyword) => {
        if (newKeyword !== keyword) {
          // 确保 keyword 是字符串类型
          keyword = Array.isArray(newKeyword) ? newKeyword[0] : String(newKeyword);
          page = 1;
          records = []; // 清空当前记录
          fetchSearchResults();
        }
      })(watch0Next)
    );
  });

  // 监听页码变化
  const watch1Source = () => routePage.params.pageNumber;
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
      (async (newPage) => {
        const pageNum = Number(newPage) || 1;
        if (pageNum !== page) {
          page = pageNum;
          records = []; // 清空当前记录
          await fetchSearchResults();
        }
      })(watch1Next)
    );
  });

  // 监听搜索类型变化
  const watch2Source = () => searchType;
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
      ((newType) => {
        console.log('Search - 搜索类型变化:', newType);
        if (keyword) {
          // 只有在有搜索关键词时才重新搜索
          records = []; // 清空当前记录
          goto(`/search/${encodeURIComponent(keyword)}?type=${newType}`);
          fetchSearchResults();
        }
      })(watch2Next)
    );
  });

  // 组件挂载时更新搜索类型
  onMount(() => {
    const typeFromQuery = String(routePage.url.searchParams.get('type') || '');
    if (typeFromQuery) {
      searchType = typeFromQuery;
    }
  });
</script>

<div>
  <div class="sticky top-0 z-50 bg-white lg:pt-4 dark:bg-gray-900">
    <div class="bg-white dark:bg-gray-900">
      <div class="mx-auto max-w-4xl">
        <SearchBar
          initialKeyword={keyword}
          initialSearchType={searchType}
          onSearch={(e, ...rest) => {
            handleSearch(e, ...rest);
          }}
        />
        <p class="p-1.5 text-lg text-gray-700 lm:text-sm dark:text-gray-300">
          共 <span class="text-accent">{totalResults}</span> 条数据和
          <span class="text-accent">{keyword}</span> 相关
        </p>
      </div>
    </div>
  </div>
  <div class="mx-auto max-w-7xl sm:px-2 lg:px-8">
    <div>
      {#each records as record (record.id)}
        <VideoRecord
          {record}
          searchKeyword={keyword}
          {searchType}
          {remarkData}
          onRemarkUpdated={(e, ...rest) => {
            handleRemarkUpdate(e, ...rest);
          }}
        />
      {/each}
    </div>
    <div class="mt-8 mb-5">
      <Pagination
        currentPage={page}
        {totalPages}
        useRouting={true}
        onUpdateCurrentPage={(e, ...rest) => {
          ((v) => (page = v))(e, ...rest);
          ((e, ...rest) => {
            handlePageChange(e, ...rest);
          })(e, ...rest);
        }}
      />
    </div>
  </div>
</div>

<style>
  /* 移除之前的sticky样式 */
</style>
