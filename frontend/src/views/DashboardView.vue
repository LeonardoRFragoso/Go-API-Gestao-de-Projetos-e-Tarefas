<script setup>
import { onMounted, computed } from 'vue'
import { useProjectsStore } from '@/stores/projects'
import { useAuthStore } from '@/stores/auth'
import { useStatsStore } from '@/stores/stats'
import { useI18n } from 'vue-i18n'
import { Folder, CheckCircle, Clock, ChevronRight, Plus, TrendingUp, AlertCircle, Zap, BarChart3 } from 'lucide-vue-next'
import SkeletonLoader from '@/components/ui/SkeletonLoader.vue'
import TaskStatsChart from '@/components/charts/TaskStatsChart.vue'
import WeeklyProgressChart from '@/components/charts/WeeklyProgressChart.vue'
import { displayColor } from '@/utils/entityColor'

const { t } = useI18n()
const projectsStore = useProjectsStore()
const authStore = useAuthStore()
const statsStore = useStatsStore()

onMounted(async () => {
  await Promise.all([
    projectsStore.fetchProjects(1, 5),
    statsStore.fetchDashboardStats()
  ])
})

const recentProjects = computed(() => projectsStore.projects.slice(0, 5))

// Stat cards stay inside the house palette (amber #F59E0B + neutrals):
// completed is the amber highlight, in-progress a softer amber and
// pending/projects neutral — no blue/green/yellow hues.
const stats = computed(() => [
  {
    label: t('dashboard.projects'),
    value: statsStore.projectsCount || projectsStore.pagination.total || 0,
    icon: Folder,
    color: 'primary',
    bgClass: 'bg-gray-100 dark:bg-dark-700',
    textClass: 'text-primary-600 dark:text-primary-400'
  },
  {
    label: t('dashboard.completedTasks'),
    value: statsStore.taskStats.done || 0,
    icon: CheckCircle,
    color: 'primary',
    bgClass: 'bg-primary-100 dark:bg-primary-900/30',
    textClass: 'text-primary-600 dark:text-primary-400'
  },
  {
    label: t('dashboard.inProgress'),
    value: statsStore.taskStats.in_progress || 0,
    icon: Clock,
    color: 'primary',
    bgClass: 'bg-primary-50 dark:bg-primary-900/20',
    textClass: 'text-primary-500 dark:text-primary-300'
  },
  {
    label: t('dashboard.pendingTasks'),
    value: statsStore.taskStats.todo || 0,
    icon: AlertCircle,
    color: 'neutral',
    bgClass: 'bg-gray-100 dark:bg-dark-700',
    textClass: 'text-gray-500 dark:text-gray-300'
  }
])

const totalTasks = computed(() => {
  return (statsStore.taskStats.todo || 0) + (statsStore.taskStats.in_progress || 0) + (statsStore.taskStats.done || 0)
})

const completionRate = computed(() => {
  const total = totalTasks.value
  if (total === 0) return 0
  return Math.round(((statsStore.taskStats.done || 0) / total) * 100)
})
</script>

<template>
  <div class="space-y-6">
    <div class="animate-fade-in">
      <h1 class="text-2xl font-bold text-gray-900 dark:text-white">
        {{ t('dashboard.welcome', { name: authStore.user?.name }) }}
      </h1>
      <p class="text-gray-600 dark:text-gray-400 mt-1">{{ t('dashboard.subtitle') }}</p>
    </div>

    <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4 md:gap-6">
      <div
        v-for="(stat, index) in stats"
        :key="stat.label"
        class="stat-card animate-slide-up"
        :style="{ animationDelay: `${index * 100}ms` }"
      >
        <div :class="[stat.bgClass, 'p-3 rounded-xl']">
          <component :is="stat.icon" :size="24" :class="stat.textClass" />
        </div>
        <div>
          <p class="text-sm text-gray-500 dark:text-gray-400">{{ stat.label }}</p>
          <SkeletonLoader v-if="statsStore.loading" type="title" width="56px" class="mt-1" />
          <p v-else class="text-2xl font-bold text-gray-900 dark:text-white">{{ stat.value }}</p>
        </div>
      </div>
    </div>

    <div class="grid grid-cols-1 lg:grid-cols-3 gap-6">
      <div class="card p-6 animate-slide-up lg:col-span-2" style="animation-delay: 300ms">
        <div class="flex items-center justify-between mb-4">
          <h2 class="text-lg font-semibold text-gray-900 dark:text-white">{{ t('dashboard.taskStats') }}</h2>
          <BarChart3 :size="20" class="text-gray-400" />
        </div>
        <SkeletonLoader v-if="statsStore.loading" type="card" height="192px" />
        <TaskStatsChart
          v-else
          :todo="statsStore.taskStats.todo || 0"
          :in-progress="statsStore.taskStats.in_progress || 0"
          :done="statsStore.taskStats.done || 0"
        />
      </div>

      <div class="card p-6 animate-slide-up" style="animation-delay: 400ms">
        <div class="flex items-center justify-between mb-4">
          <h2 class="text-lg font-semibold text-gray-900 dark:text-white">{{ t('dashboard.progress') }}</h2>
          <Zap :size="20" class="text-primary-500" />
        </div>
        <div v-if="statsStore.loading" class="space-y-3">
          <SkeletonLoader type="text" width="70%" />
          <SkeletonLoader type="text" width="55%" />
          <SkeletonLoader type="text" width="65%" />
        </div>
        <div v-else class="space-y-4">
          <div>
            <div class="flex items-center justify-between mb-2">
              <span class="text-sm font-medium text-gray-700 dark:text-gray-300">{{ t('dashboard.completionRate') }}</span>
              <span class="text-2xl font-bold text-gray-900 dark:text-white">{{ completionRate }}%</span>
            </div>
            <div class="w-full bg-gray-200 dark:bg-dark-700 rounded-full h-2">
              <div
                class="bg-gradient-to-r from-primary-400 to-primary-600 h-2 rounded-full transition-all duration-500"
                :style="{ width: completionRate + '%' }"
              />
            </div>
          </div>
          <div class="pt-4 border-t border-gray-100 dark:border-dark-700">
            <p class="text-sm text-gray-600 dark:text-gray-400 mb-3">{{ t('dashboard.taskBreakdown') }}</p>
            <div class="space-y-2">
              <div class="flex justify-between items-center text-sm">
                <span class="text-gray-600 dark:text-gray-400">{{ t('dashboard.completed') }}</span>
                <span class="font-semibold text-primary-600 dark:text-primary-400">{{ statsStore.taskStats.done || 0 }}</span>
              </div>
              <div class="flex justify-between items-center text-sm">
                <span class="text-gray-600 dark:text-gray-400">{{ t('dashboard.inProgress') }}</span>
                <span class="font-semibold text-primary-500 dark:text-primary-300">{{ statsStore.taskStats.in_progress || 0 }}</span>
              </div>
              <div class="flex justify-between items-center text-sm">
                <span class="text-gray-600 dark:text-gray-400">{{ t('dashboard.pending') }}</span>
                <span class="font-semibold text-gray-500 dark:text-gray-300">{{ statsStore.taskStats.todo || 0 }}</span>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <div class="card p-6 animate-slide-up" style="animation-delay: 450ms">
      <div class="flex items-center justify-between mb-4">
        <h2 class="text-lg font-semibold text-gray-900 dark:text-white">{{ t('dashboard.weeklyProgress') }}</h2>
        <TrendingUp :size="20" class="text-gray-400" />
      </div>
      <SkeletonLoader v-if="statsStore.loading" type="card" height="192px" />
      <WeeklyProgressChart v-else :data="statsStore.weeklyData" />
    </div>

    <div class="card animate-slide-up" style="animation-delay: 550ms">
      <div class="p-4 md:p-6 border-b border-gray-100 dark:border-dark-700">
        <div class="flex items-center justify-between">
          <h2 class="text-lg font-semibold text-gray-900 dark:text-white flex items-center gap-2">
            <Folder :size="20" />
            {{ t('dashboard.recentProjects') }}
          </h2>
          <RouterLink 
            to="/projects" 
            class="text-sm text-primary-600 dark:text-primary-400 hover:text-primary-700 dark:hover:text-primary-300 font-medium flex items-center gap-1"
          >
            {{ t('common.seeAll') }}
            <ChevronRight :size="16" />
          </RouterLink>
        </div>
      </div>

      <div v-if="projectsStore.loading" class="p-6 space-y-4">
        <div v-for="i in 3" :key="i" class="flex items-center gap-4">
          <SkeletonLoader type="circle" height="12px" width="12px" />
          <div class="flex-1">
            <SkeletonLoader type="text" width="60%" />
            <SkeletonLoader type="text" width="30%" height="12px" />
          </div>
        </div>
      </div>

      <div v-else-if="recentProjects.length === 0" class="p-8 text-center">
        <div class="w-16 h-16 mx-auto mb-4 bg-gray-100 dark:bg-dark-700 rounded-full flex items-center justify-center">
          <Folder :size="32" class="text-gray-400" />
        </div>
        <p class="text-gray-500 dark:text-gray-400 mb-4">{{ t('dashboard.noProjects') }}</p>
        <RouterLink to="/projects" class="btn-primary inline-flex items-center gap-2">
          <Plus :size="18" />
          {{ t('projects.newProject') }}
        </RouterLink>
      </div>

      <ul v-else class="divide-y divide-gray-100 dark:divide-dark-700">
        <li 
          v-for="(project, index) in recentProjects" 
          :key="project.id" 
          class="group"
        >
          <RouterLink 
            :to="`/projects/${project.id}`" 
            class="flex items-center p-4 hover:bg-gray-50 dark:hover:bg-dark-700/50 transition-colors"
          >
            <div 
              class="w-3 h-3 rounded-full mr-3 ring-2 ring-white dark:ring-dark-800" 
              :style="{ backgroundColor: displayColor(project.color) }"
            />
            <div class="flex-1 min-w-0">
              <p class="font-medium text-gray-900 dark:text-white truncate">{{ project.name }}</p>
              <p class="text-sm text-gray-500 dark:text-gray-400">
                {{ project.board_count || 0 }} {{ (project.board_count || 0) === 1 ? t('projects.board') : t('projects.boards') }}
                <span class="mx-1">&bull;</span>
                {{ project.member_count || 1 }} {{ (project.member_count || 1) === 1 ? t('projects.member') : t('projects.members') }}
              </p>
            </div>
            <ChevronRight 
              :size="20" 
              class="text-gray-400 group-hover:text-gray-600 dark:group-hover:text-gray-300 group-hover:translate-x-1 transition-all" 
            />
          </RouterLink>
        </li>
      </ul>
    </div>
  </div>
</template>
