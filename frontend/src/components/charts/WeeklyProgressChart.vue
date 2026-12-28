<script setup>
import { computed } from 'vue'
import { Bar } from 'vue-chartjs'
import { Chart as ChartJS, CategoryScale, LinearScale, BarElement, Title, Tooltip, Legend } from 'chart.js'
import { useI18n } from 'vue-i18n'
import { useSettingsStore } from '@/stores/settings'

ChartJS.register(CategoryScale, LinearScale, BarElement, Title, Tooltip, Legend)

const { t } = useI18n()
const settingsStore = useSettingsStore()

const props = defineProps({
  data: {
    type: Array,
    default: () => [3, 5, 2, 8, 4, 6, 1]
  }
})

const days = computed(() => {
  const locale = settingsStore.locale === 'pt-BR' ? 'pt-BR' : 'en-US'
  const today = new Date()
  const labels = []
  for (let i = 6; i >= 0; i--) {
    const date = new Date(today)
    date.setDate(date.getDate() - i)
    // pt-BR short weekdays come with a trailing dot ("seg.", "ter."...)
    // which crowds the axis; strip it so all 7 labels fit cleanly.
    labels.push(date.toLocaleDateString(locale, { weekday: 'short' }).replace(/\.$/, ''))
  }
  return labels
})

const chartData = computed(() => ({
  labels: days.value,
  datasets: [{
    label: t('tasks.completedTasks') || 'Completed',
    data: props.data,
    backgroundColor: '#F59E0B',
    borderRadius: 6,
    borderSkipped: false,
    maxBarThickness: 32
  }]
}))

const chartOptions = computed(() => ({
  responsive: true,
  maintainAspectRatio: false,
  plugins: {
    legend: {
      display: false
    },
    tooltip: {
      backgroundColor: settingsStore.darkMode ? '#141414' : '#ffffff',
      titleColor: settingsStore.darkMode ? '#f5f5f5' : '#1f2937',
      bodyColor: settingsStore.darkMode ? '#d4d4d4' : '#4b5563',
      borderColor: settingsStore.darkMode ? '#262626' : '#e5e7eb',
      borderWidth: 1,
      padding: 12,
      cornerRadius: 8
    }
  },
  scales: {
    x: {
      grid: {
        display: false
      },
      ticks: {
        color: settingsStore.darkMode ? '#a3a3a3' : '#6b7280',
        autoSkip: false,
        maxRotation: 0,
        minRotation: 0,
        font: {
          size: 11
        }
      }
    },
    y: {
      beginAtZero: true,
      grid: {
        color: settingsStore.darkMode ? '#262626' : '#e5e7eb'
      },
      ticks: {
        color: settingsStore.darkMode ? '#a3a3a3' : '#6b7280',
        stepSize: 1
      }
    }
  }
}))
</script>

<template>
  <div class="w-full h-48">
    <Bar :data="chartData" :options="chartOptions" />
  </div>
</template>
