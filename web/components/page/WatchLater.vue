<template>
  <div class="relative min-h-screen overflow-hidden pb-20 md:pb-0">
    <div class="pointer-events-none absolute inset-0">
      <div class="absolute -top-32 -right-20 h-96 w-96 rounded-full bg-accent/5 blur-3xl" />
      <div class="absolute top-1/4 -left-32 h-80 w-80 rounded-full bg-accent/3 blur-3xl" />
    </div>

    <div class="relative py-6">
      <div class="mx-auto max-w-[1800px] sm:px-2 lg:px-8">
        <div class="mb-6">
          <div class="glass-card overflow-hidden">
            <div class="px-5 py-4 md:px-6 md:py-5">
              <div class="flex flex-wrap items-center justify-between gap-4">
                <div class="flex items-center gap-3 md:gap-4">
                  <div
                    class="flex h-11 w-11 items-center justify-center rounded-xl bg-accent shadow-md shadow-accent/20 md:h-12 md:w-12"
                  >
                    <svg
                      class="h-5 w-5 text-white md:h-6 md:w-6"
                      fill="none"
                      viewBox="0 0 24 24"
                      stroke="currentColor"
                      stroke-width="2"
                    >
                      <path
                        stroke-linecap="round"
                        stroke-linejoin="round"
                        d="M12 8v4l3 3m6-3a9 9 0 11-18 0 9 9 0 0118 0z"
                      />
                    </svg>
                  </div>
                  <div>
                    <h1 class="text-xl font-bold text-gray-900 md:text-2xl dark:text-white">
                      稍后再看
                    </h1>
                    <p class="mt-0.5 text-xs text-gray-500 md:text-sm dark:text-gray-400">
                      保存你想稍后观看的视频
                      <span class="text-gray-400 dark:text-gray-500">
                        · 热区 {{ backlogStats.hot_count }}/{{ backlogStats.capacity }}</span
                      >
                    </p>
                  </div>
                </div>

                <div class="flex items-center gap-3 md:gap-4">
                  <div class="flex items-center gap-2.5">
                    <div class="flex flex-col">
                      <span
                        class="text-[0.625rem] tracking-wider text-gray-500 uppercase dark:text-gray-400"
                        >视频总数</span
                      >
                      <span
                        class="text-base leading-tight font-bold text-gray-900 md:text-lg dark:text-gray-100"
                        >{{ videos.length }}</span
                      >
                    </div>
                    <div class="h-8 w-px bg-gray-200 dark:bg-gray-700" />
                    <div class="flex flex-col">
                      <span
                        class="text-[0.625rem] tracking-wider text-gray-500 uppercase dark:text-gray-400"
                        >当前显示</span
                      >
                      <span class="text-base leading-tight font-bold text-accent md:text-lg">{{
                        filteredVideos.length
                      }}</span>
                    </div>
                  </div>
                  <div
                    v-if="syncing"
                    class="flex items-center gap-1.5 rounded-full bg-accent/10 px-2.5 py-1 text-accent"
                  >
                    <svg class="h-3.5 w-3.5 animate-spin" fill="none" viewBox="0 0 24 24">
                      <circle
                        class="opacity-25"
                        cx="12"
                        cy="12"
                        r="10"
                        stroke="currentColor"
                        stroke-width="4"
                      />
                      <path
                        class="opacity-75"
                        fill="currentColor"
                        d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"
                      />
                    </svg>
                    <span class="text-[0.6875rem] font-medium">同步中</span>
                  </div>
                </div>
              </div>

              <div
                class="mt-4 inline-flex items-center gap-1 rounded-xl bg-gray-100/80 p-1 dark:bg-white/5"
              >
                <button
                  v-for="tab in tabs"
                  :key="tab.value"
                  class="flex items-center gap-1.5 rounded-lg px-4 py-1.5 text-xs font-medium transition-colors"
                  :class="
                    viewMode === tab.value
                      ? 'bg-white text-accent shadow-sm dark:bg-gray-700 dark:text-white'
                      : 'text-gray-500 hover:text-gray-700 dark:text-gray-400 dark:hover:text-gray-200'
                  "
                  @click="switchView(tab.value)"
                >
                  {{ tab.label }}
                  <span
                    v-if="tab.value === 'backlog'"
                    class="rounded bg-gray-200 px-1 text-[0.625rem] text-gray-600 dark:bg-gray-600 dark:text-gray-200"
                  >
                    {{ backlogStats.counts.cold || 0 }}
                  </span>
                </button>
              </div>
            </div>
          </div>
        </div>

        <div v-if="viewMode === 'hot'" class="glass-card overflow-hidden">
          <div
            class="flex items-center justify-between border-b border-glass-border bg-white/30 px-5 py-3.5 dark:bg-white/5"
          >
            <div class="flex items-center gap-2">
              <svg
                class="h-5 w-5 text-accent"
                fill="none"
                viewBox="0 0 24 24"
                stroke="currentColor"
                stroke-width="1.8"
              >
                <path
                  stroke-linecap="round"
                  stroke-linejoin="round"
                  d="M19 11H5m14 0a2 2 0 012 2v6a2 2 0 01-2 2H5a2 2 0 01-2-2v-6a2 2 0 012-2m14 0V9a2 2 0 00-2-2M5 11V9a2 2 0 012-2m0 0V5a2 2 0 012-2h6a2 2 0 012 2v2M7 7h10"
                />
              </svg>
              <h2 class="text-base font-semibold text-gray-900 dark:text-gray-100">视频列表</h2>
            </div>
            <div class="flex items-center space-x-3">
              <button
                v-if="!selectMode && videos.length > 0"
                class="flex items-center gap-1.5 rounded-xl bg-accent/10 px-4 py-1.5 text-xs font-medium text-accent transition-all duration-200 hover:bg-accent/20"
                @click="enterSelectMode"
              >
                <svg
                  class="h-3.5 w-3.5"
                  fill="none"
                  viewBox="0 0 24 24"
                  stroke="currentColor"
                  stroke-width="2"
                >
                  <path
                    stroke-linecap="round"
                    stroke-linejoin="round"
                    d="M9 5H7a2 2 0 00-2 2v12a2 2 0 002 2h10a2 2 0 002-2V7a2 2 0 00-2-2h-2M9 5a2 2 0 002 2h2a2 2 0 002-2M9 5a2 2 0 012-2h2a2 2 0 012 2m-6 9l2 2 4-4"
                  />
                </svg>
                批量管理
              </button>
            </div>
          </div>

          <div
            v-if="selectMode"
            class="flex flex-wrap items-center justify-between gap-2 border-b border-glass-border bg-accent/8 px-5 py-3 dark:bg-accent/12"
          >
            <div class="flex items-center space-x-4">
              <label class="group flex cursor-pointer items-center space-x-2">
                <input
                  type="checkbox"
                  :checked="allFilteredSelected"
                  :indeterminate.prop="someFilteredSelected"
                  class="h-4 w-4 rounded-lg border-gray-300 text-accent transition-colors focus:ring-accent focus:ring-offset-0 dark:border-gray-600"
                  @change="toggleSelectAllFiltered"
                />
                <span
                  class="text-sm font-medium text-gray-700 transition-colors group-hover:text-accent dark:text-gray-300"
                  >全选当前 ({{ filteredVideos.length }})</span
                >
              </label>
              <span
                class="inline-flex items-center gap-1.5 rounded-lg bg-accent/15 px-2.5 py-1 text-xs font-semibold text-accent"
              >
                <svg
                  class="h-3 w-3"
                  fill="none"
                  viewBox="0 0 24 24"
                  stroke="currentColor"
                  stroke-width="2"
                >
                  <path stroke-linecap="round" stroke-linejoin="round" d="M5 13l4 4L19 7" />
                </svg>
                已选 {{ selectedBvids.size }} 个
              </span>
            </div>
            <div class="flex items-center space-x-2">
              <button
                :disabled="selectedBvids.size === 0 || deleting"
                class="flex items-center gap-1.5 rounded-xl bg-red-500 px-4 py-1.5 text-xs font-semibold text-white shadow-md shadow-red-500/20 transition-all duration-200 hover:bg-red-600 disabled:cursor-not-allowed disabled:opacity-50"
                @click="batchDeleteSelected"
              >
                <svg
                  v-if="deleting"
                  class="h-3.5 w-3.5 animate-spin"
                  fill="none"
                  viewBox="0 0 24 24"
                >
                  <circle
                    class="opacity-25"
                    cx="12"
                    cy="12"
                    r="10"
                    stroke="currentColor"
                    stroke-width="4"
                  />
                  <path
                    class="opacity-75"
                    fill="currentColor"
                    d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z"
                  />
                </svg>
                <svg
                  v-else
                  class="h-3.5 w-3.5"
                  fill="none"
                  viewBox="0 0 24 24"
                  stroke="currentColor"
                  stroke-width="2"
                >
                  <path
                    stroke-linecap="round"
                    stroke-linejoin="round"
                    d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16"
                  />
                </svg>
                <span>{{ deleting ? '删除中...' : '删除选中' }}</span>
              </button>
              <button
                :disabled="deleting"
                class="rounded-xl px-4 py-1.5 text-xs font-semibold text-gray-600 transition-all duration-200 hover:bg-gray-100 disabled:opacity-50 dark:text-gray-400 dark:hover:bg-gray-700"
                @click="exitSelectMode"
              >
                取消
              </button>
            </div>
          </div>

          <VideoFilterBar
            v-if="!loading && videos.length > 0"
            v-model:sort-key="sortKey"
            v-model:sort-order="sortOrder"
            v-model:selected-category="selectedCategory"
            v-model:selected-owner="selectedOwner"
            :sort-options="sortOptions"
            :all-categories="allCategories"
            :all-owners="allOwners"
          />

          <div class="p-6">
            <div v-if="loading" class="flex justify-center py-20">
              <div class="glass-card flex items-center gap-3 px-6 py-4">
                <svg class="h-5 w-5 animate-spin text-accent" fill="none" viewBox="0 0 24 24">
                  <circle
                    class="opacity-25"
                    cx="12"
                    cy="12"
                    r="10"
                    stroke="currentColor"
                    stroke-width="4"
                  />
                  <path
                    class="opacity-75"
                    fill="currentColor"
                    d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"
                  />
                </svg>
                <span class="text-sm font-medium text-gray-700 dark:text-gray-300">加载中...</span>
              </div>
            </div>

            <div v-else-if="error" class="py-20 text-center">
              <div
                class="mx-auto mb-4 flex h-20 w-20 items-center justify-center rounded-full bg-red-50 dark:bg-red-900/20"
              >
                <svg
                  class="h-10 w-10 text-red-400"
                  fill="none"
                  viewBox="0 0 24 24"
                  stroke="currentColor"
                >
                  <path
                    stroke-linecap="round"
                    stroke-linejoin="round"
                    stroke-width="2"
                    d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-3L13.732 4c-.77-1.333-2.694-1.333-3.464 0L3.34 16c-.77 1.333.192 3 1.732 3z"
                  />
                </svg>
              </div>
              <p class="font-medium text-red-500 dark:text-red-400">{{ error }}</p>
              <button
                class="mt-5 rounded-xl bg-accent px-5 py-2.5 font-medium text-white shadow-lg shadow-accent/20 transition-all duration-200 hover:bg-accent/90"
                @click="fetchWatchLater"
              >
                重试
              </button>
            </div>

            <div v-else-if="videos.length === 0" class="py-20 text-center">
              <div
                class="mx-auto mb-4 flex h-20 w-20 items-center justify-center rounded-full bg-gray-100 dark:bg-gray-800"
              >
                <svg
                  class="h-10 w-10 text-gray-400"
                  fill="none"
                  viewBox="0 0 24 24"
                  stroke="currentColor"
                >
                  <path
                    stroke-linecap="round"
                    stroke-linejoin="round"
                    stroke-width="2"
                    d="M12 8v4l3 3m6-3a9 9 0 11-18 0 9 9 0 0118 0z"
                  />
                </svg>
              </div>
              <h3 class="text-lg font-medium text-gray-700 dark:text-gray-300">稍后再看列表为空</h3>
              <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">
                在 B 站添加视频到稍后再看吧
              </p>
            </div>

            <div v-else-if="filteredVideos.length === 0" class="py-20 text-center">
              <div
                class="mx-auto mb-4 flex h-20 w-20 items-center justify-center rounded-full bg-gray-100 dark:bg-gray-800"
              >
                <svg
                  class="h-10 w-10 text-gray-400"
                  fill="none"
                  viewBox="0 0 24 24"
                  stroke="currentColor"
                >
                  <path
                    stroke-linecap="round"
                    stroke-linejoin="round"
                    stroke-width="2"
                    d="M21 21l-6-6m2-5a7 7 0 11-14 0 7 7 0 0114 0z"
                  />
                </svg>
              </div>
              <h3 class="text-lg font-medium text-gray-700 dark:text-gray-300">没有匹配的视频</h3>
              <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">尝试调整筛选条件</p>
            </div>

            <div
              v-else
              class="stagger-children grid gap-3"
              style="grid-template-columns: repeat(auto-fill, minmax(220px, 1fr))"
            >
              <VideoGridCard
                v-for="video in filteredVideos"
                :key="video.bvid"
                :video="video"
                :select-mode="selectMode"
                :is-selected="isSelected(video.bvid)"
                :time-field="'add_at'"
                @click="openVideo(video)"
                @toggle-select="toggleSelect(video.bvid)"
              >
                <template #actions="{ video: v }">
                  <div
                    class="glass-icon-btn !h-6 !w-6"
                    title="下载"
                    @click.stop.prevent="handleDownload(v)"
                  >
                    <svg
                      class="h-3 w-3"
                      fill="none"
                      viewBox="0 0 24 24"
                      stroke="currentColor"
                      stroke-width="2"
                    >
                      <path
                        stroke-linecap="round"
                        stroke-linejoin="round"
                        d="M4 16v1a3 3 0 003 3h10a3 3 0 003-3v-1m-4-4l-4 4m0 0l-4-4m4 4V4"
                      />
                    </svg>
                  </div>
                  <div
                    class="glass-icon-btn !h-6 !w-6 hover:!bg-red-500/20 hover:!text-red-500"
                    title="从稍后再看移除"
                    @click.stop="confirmDeleteOne(v)"
                  >
                    <svg
                      class="h-3 w-3"
                      fill="none"
                      viewBox="0 0 24 24"
                      stroke="currentColor"
                      stroke-width="2"
                    >
                      <path
                        stroke-linecap="round"
                        stroke-linejoin="round"
                        d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16"
                      />
                    </svg>
                  </div>
                </template>
              </VideoGridCard>
            </div>
          </div>
        </div>

        <WatchLaterBacklog v-else @changed="onBacklogChanged" />
      </div>
    </div>

    <div
      v-if="confirmDialog.show"
      class="fixed inset-0 z-50 flex items-center justify-center bg-black/50"
      @click.self="cancelConfirm"
    >
      <div class="mx-4 w-full max-w-sm rounded-lg bg-white p-4 shadow-xl dark:bg-gray-800">
        <div class="flex items-start space-x-3">
          <div
            class="flex h-9 w-9 flex-shrink-0 items-center justify-center rounded-full bg-red-100 dark:bg-red-900/30"
          >
            <svg
              class="h-5 w-5 text-red-600 dark:text-red-400"
              fill="none"
              viewBox="0 0 24 24"
              stroke="currentColor"
            >
              <path
                stroke-linecap="round"
                stroke-linejoin="round"
                stroke-width="2"
                d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-3L13.732 4c-.77-1.333-2.694-1.333-3.464 0L3.34 16c-.77 1.333.192 3 1.732 3z"
              />
            </svg>
          </div>
          <div class="flex-1">
            <h3 class="text-sm font-medium text-gray-900 dark:text-gray-100">
              {{ confirmDialog.title }}
            </h3>
            <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">{{ confirmDialog.message }}</p>
          </div>
        </div>
        <div class="mt-4 flex justify-end space-x-2">
          <button
            :disabled="deleting"
            class="rounded-md bg-gray-100 px-3 py-1.5 text-xs text-gray-700 transition-colors hover:bg-gray-200 disabled:opacity-50 dark:bg-gray-700 dark:text-gray-300 dark:hover:bg-gray-600"
            @click="cancelConfirm"
          >
            取消
          </button>
          <button
            :disabled="deleting"
            class="flex items-center space-x-1 rounded-md bg-red-500 px-3 py-1.5 text-xs text-white transition-colors hover:bg-red-600 disabled:opacity-50"
            @click="executeConfirmedDelete"
          >
            <svg v-if="deleting" class="h-3 w-3 animate-spin" fill="none" viewBox="0 0 24 24">
              <circle
                class="opacity-25"
                cx="12"
                cy="12"
                r="10"
                stroke="currentColor"
                stroke-width="4"
              />
              <path
                class="opacity-75"
                fill="currentColor"
                d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z"
              />
            </svg>
            <span>{{ deleting ? '删除中...' : '确认删除' }}</span>
          </button>
        </div>
      </div>
    </div>

    <div
      v-if="toast.show"
      class="fixed bottom-6 left-1/2 z-50 -translate-x-1/2 rounded-md px-4 py-2 text-sm text-white shadow-lg"
      :class="toast.type === 'error' ? 'bg-red-500' : 'bg-green-500'"
    >
      {{ toast.message }}
    </div>

    <DownloadDialog
      v-model:show="showDownloadDialog"
      :video-info="currentVideo"
      @download-complete="handleDownloadComplete"
    />

    <FavoriteDialog
      v-model="showFavoriteDialog"
      :video-info="currentVideo"
      @favorite-done="handleFavoriteDone"
    />
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted, nextTick, watch } from 'vue';
import { useAsyncData, useRoute } from '#imports';
import { showNotify } from 'vant';
import 'vant/es/notify/style';
import {
  getWatchLaterList,
  getWatchLaterLocal,
  removeFromWatchLater,
  batchRemoveFromWatchLater,
  batchCheckFavoriteStatus,
  getWatchLaterBacklogStats
} from '~/utils/api';
import VideoGridCard from '../VideoGridCard.vue';
import VideoFilterBar from '../VideoFilterBar.vue';
import DownloadDialog from '../DownloadDialog.vue';
import FavoriteDialog from '../FavoriteDialog.vue';
import WatchLaterBacklog from './WatchLaterBacklog.vue';

let imageObserver = null;

function initImageObserver() {
  if (imageObserver) return;
  imageObserver = new IntersectionObserver(
    (entries) => {
      entries.forEach((entry) => {
        if (entry.isIntersecting) {
          const img = entry.target;
          const src = img.dataset.src;
          if (src) {
            img.src = src;
            img.removeAttribute('data-src');
          }
          imageObserver.unobserve(img);
        }
      });
    },
    { rootMargin: '200px' }
  );
}

function observeImages() {
  nextTick(() => {
    if (!imageObserver) initImageObserver();
    document.querySelectorAll('img[data-src]').forEach((img) => {
      imageObserver.observe(img);
    });
  });
}

const loading = ref(false);
const syncing = ref(false);
const deleting = ref(false);
const error = ref('');
const videos = ref([]);

const route = useRoute();
const viewMode = ref(route.query.view === 'backlog' ? 'backlog' : 'hot');
const backlogStats = ref({ hot_count: 0, capacity: 1000, counts: {}, total: 0 });
const tabs = [
  { value: 'hot', label: '官方列表' },
  { value: 'backlog', label: '待看台账' }
];

const sortKey = ref('add_at');
const sortOrder = ref('desc');
const selectedOwner = ref('');
const selectedCategory = ref('');

const selectMode = ref(false);
const selectedBvids = ref(new Set());
const confirmDialog = ref({ show: false, title: '', message: '', action: null });
const toast = ref({ show: false, message: '', type: 'success', timer: null });

const showDownloadDialog = ref(false);
const showFavoriteDialog = ref(false);
const currentVideo = ref({});
const favoriteStatus = ref({});

const sortOptions = [
  { key: 'add_at', label: '加入时间' },
  { key: 'duration', label: '时长' },
  { key: 'owner_name', label: '发布者' }
];

const allOwners = computed(() => {
  const map = {};
  for (const v of videos.value) {
    const name = v.owner_name || '未知';
    map[name] = (map[name] || 0) + 1;
  }
  return Object.entries(map)
    .map(([name, count]) => ({ name, count }))
    .sort((a, b) => b.count - a.count);
});

const allCategories = computed(() => {
  const map = {};
  for (const v of videos.value) {
    const name = v.tname || '未知分区';
    map[name] = (map[name] || 0) + 1;
  }
  return Object.entries(map)
    .map(([tname, count]) => ({ tname, count }))
    .sort((a, b) => b.count - a.count);
});

const filteredVideos = computed(() => {
  let list = [...videos.value];
  if (selectedOwner.value) {
    list = list.filter((v) => v.owner_name === selectedOwner.value);
  }
  if (selectedCategory.value) {
    list = list.filter((v) => (v.tname || '未知分区') === selectedCategory.value);
  }
  list.sort((a, b) => {
    let va = a[sortKey.value];
    let vb = b[sortKey.value];
    if (sortKey.value === 'owner_name') {
      va = (va || '').toLowerCase();
      vb = (vb || '').toLowerCase();
      return sortOrder.value === 'asc' ? va.localeCompare(vb) : vb.localeCompare(va);
    }
    va = va || 0;
    vb = vb || 0;
    return sortOrder.value === 'asc' ? va - vb : vb - va;
  });
  return list;
});

const filteredBvids = computed(() => filteredVideos.value.map((v) => v.bvid));
const allFilteredSelected = computed(
  () =>
    filteredBvids.value.length > 0 && filteredBvids.value.every((b) => selectedBvids.value.has(b))
);
const someFilteredSelected = computed(
  () => !allFilteredSelected.value && filteredBvids.value.some((b) => selectedBvids.value.has(b))
);

function isSelected(bvid) {
  return selectedBvids.value.has(bvid);
}

function toggleSelect(bvid) {
  const next = new Set(selectedBvids.value);
  if (next.has(bvid)) {
    next.delete(bvid);
  } else {
    next.add(bvid);
  }
  selectedBvids.value = next;
}

function toggleSelectAllFiltered() {
  const next = new Set(selectedBvids.value);
  if (allFilteredSelected.value) {
    filteredBvids.value.forEach((b) => next.delete(b));
  } else {
    filteredBvids.value.forEach((b) => next.add(b));
  }
  selectedBvids.value = next;
}

function enterSelectMode() {
  selectMode.value = true;
  selectedBvids.value = new Set();
}

function exitSelectMode() {
  selectMode.value = false;
  selectedBvids.value = new Set();
}

function showToast(message, type = 'success') {
  if (toast.value.timer) clearTimeout(toast.value.timer);
  toast.value = {
    show: true,
    message,
    type,
    timer: setTimeout(() => {
      toast.value.show = false;
    }, 3000)
  };
}

function confirmDeleteOne(video) {
  confirmDialog.value = {
    show: true,
    title: '从稍后再看移除',
    message: `确定要从稍后再看移除「${video.title}」吗？该操作会同时从 B 站稍后再看列表删除。`,
    action: async () => {
      deleting.value = true;
      try {
        const response = await removeFromWatchLater(video.bvid);
        if (response.data.status === 'success') {
          videos.value = videos.value.filter((v) => v.bvid !== video.bvid);
          showToast('已移除');
        } else {
          showToast(response.data.message || '删除失败', 'error');
        }
      } catch (e) {
        showToast('请求失败: ' + (e.message || '未知错误'), 'error');
      } finally {
        deleting.value = false;
      }
    }
  };
}

function batchDeleteSelected() {
  const count = selectedBvids.value.size;
  if (count === 0) return;
  confirmDialog.value = {
    show: true,
    title: `批量删除 ${count} 个视频`,
    message: `确定要从稍后再看移除选中的 ${count} 个视频吗？该操作会同时从 B 站稍后再看列表删除，且不可撤销。`,
    action: async () => {
      deleting.value = true;
      try {
        const bvids = Array.from(selectedBvids.value);
        const response = await batchRemoveFromWatchLater(bvids);
        if (response.data.status === 'success') {
          const data = response.data.data || {};
          const failedBvids = new Set(
            (data.results || []).filter((r) => !r.success).map((r) => r.bvid)
          );
          videos.value = videos.value.filter(
            (v) => !selectedBvids.value.has(v.bvid) || failedBvids.has(v.bvid)
          );
          selectedBvids.value = failedBvids;
          const success = data.success || 0;
          const failed = data.failed || 0;
          if (failed === 0) {
            showToast(`成功删除 ${success} 个视频`);
            exitSelectMode();
          } else {
            showToast(`成功 ${success} 个，失败 ${failed} 个`, 'error');
          }
        } else {
          showToast(response.data.message || '批量删除失败', 'error');
        }
      } catch (e) {
        showToast('请求失败: ' + (e.message || '未知错误'), 'error');
      } finally {
        deleting.value = false;
      }
    }
  };
}

function cancelConfirm() {
  if (deleting.value) return;
  confirmDialog.value = { show: false, title: '', message: '', action: null };
}

async function executeConfirmedDelete() {
  const action = confirmDialog.value.action;
  if (!action) return;
  try {
    await action();
  } finally {
    if (!deleting.value) {
      confirmDialog.value = { show: false, title: '', message: '', action: null };
    }
  }
}

const { data: initialData } = await useAsyncData('watchlater-initial', async () => {
  try {
    const response = await getWatchLaterList();
    if (response.data.status === 'success') {
      return { videos: response.data.data.list || [] };
    }
    return { videos: [] };
  } catch (error) {
    console.error('SSR 获取稍后再看失败:', error);
    return { videos: [] };
  }
});

if (initialData.value?.videos?.length > 0) {
  videos.value = initialData.value.videos;
}

onMounted(async () => {
  initImageObserver();
  fetchBacklogStats();
  if (videos.value.length === 0) {
    await fetchLocal();
  }
  observeImages();
  syncFromBilibili();
});

watch(videos, () => {
  observeImages();
});

onUnmounted(() => {
  if (imageObserver) {
    imageObserver.disconnect();
    imageObserver = null;
  }
});

async function fetchWatchLater() {
  loading.value = true;
  error.value = '';
  videos.value = [];
  try {
    const response = await getWatchLaterList();
    if (response.data.status === 'success') {
      videos.value = response.data.data.list || [];
    } else {
      error.value = response.data.message || '获取稍后再看列表失败';
    }
  } catch (e) {
    error.value = '请求失败: ' + (e.message || '未知错误');
  } finally {
    loading.value = false;
  }
}

async function fetchLocal() {
  loading.value = true;
  try {
    const response = await getWatchLaterLocal({ size: 500 });
    if (response.data.status === 'success') {
      const list = response.data.data.list || [];
      if (list.length > 0) {
        videos.value = list;
      }
    }
  } catch (e) {
    console.warn('读取本地数据库失败:', e);
  } finally {
    loading.value = false;
  }
  checkFavoriteStatus();
}

async function syncFromBilibili() {
  syncing.value = true;
  try {
    const response = await getWatchLaterList();
    if (response.data.status === 'success') {
      videos.value = response.data.data.list || [];
    }
  } catch (e) {
    console.warn('后台同步失败:', e);
  } finally {
    syncing.value = false;
  }
  checkFavoriteStatus();
}

async function fetchBacklogStats() {
  try {
    const response = await getWatchLaterBacklogStats();
    if (response.data.status === 'success') {
      backlogStats.value = response.data.data;
    }
  } catch (e) {
    console.warn('读取待看台账统计失败:', e);
  }
}

async function onBacklogChanged() {
  await fetchBacklogStats();
  await syncFromBilibili();
}

function switchView(mode) {
  viewMode.value = mode;
  if (mode === 'hot') {
    syncFromBilibili();
  }
  fetchBacklogStats();
}

async function checkFavoriteStatus() {
  try {
    const aids = videos.value.filter((v) => v.aid).map((v) => parseInt(v.aid, 10));
    if (aids.length === 0) return;
    const response = await batchCheckFavoriteStatus({ aids });
    if (response.data.status === 'success') {
      const list = response.data.data || [];
      const statusMap = {};
      for (const item of list) {
        statusMap[String(item.aid)] = item;
      }
      favoriteStatus.value = statusMap;
    }
  } catch (e) {
    console.warn('检查收藏状态失败:', e);
  }
}

function handleFavoriteDone() {
  checkFavoriteStatus();
}

function handleDownload(video) {
  currentVideo.value = {
    title: video.title,
    author: video.owner_name,
    bvid: video.bvid,
    cover: video.pic,
    cid: video.cid || 0
  };
  showDownloadDialog.value = true;
}

function handleDownloadComplete() {
  showNotify({ type: 'success', message: '下载完成' });
}

function openVideo(video) {
  if (video.link) {
    window.open(video.link, '_blank');
  }
}
</script>
