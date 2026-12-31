<script setup>
import { onMounted, ref, computed } from 'vue'
import { useRoute } from 'vue-router'
import { useBoardsStore } from '@/stores/boards'
import { useTasksStore } from '@/stores/tasks'
import { useI18n } from 'vue-i18n'
import { useToast } from 'vue-toastification'
import draggable from 'vuedraggable'
import { ChevronLeft, Plus, X, Search, ListChecks, ChevronDown, ChevronRight, CheckCircle2, Circle } from 'lucide-vue-next'
import BaseModal from '@/components/ui/BaseModal.vue'
import TaskPriorityBadge from '@/components/ui/TaskPriorityBadge.vue'
import DueDateBadge from '@/components/ui/DueDateBadge.vue'
import UserAvatar from '@/components/ui/UserAvatar.vue'
import SearchBar from '@/components/ui/SearchBar.vue'
import FilterDropdown from '@/components/ui/FilterDropdown.vue'
import SkeletonLoader from '@/components/ui/SkeletonLoader.vue'

const { t } = useI18n()
const toast = useToast()
const route = useRoute()
const boardsStore = useBoardsStore()
const tasksStore = useTasksStore()

const showTaskModal = ref(false)
const selectedTask = ref(null)
const newTask = ref({ title: '', description: '', priority: 'medium', list_id: '' })
const searchQuery = ref('')
const filters = ref({})
const subtasks = ref([])
const subtasksOpen = ref(true)
const newSubtaskTitle = ref('')

// List names that mark a task as completed (mirrors the backend's
// models.DoneListNames, used for subtask progress).
const DONE_LIST_NAMES = ['Done', 'Concluído', 'Concluido', 'Feito']

const listNameById = computed(() => {
  const map = {}
  for (const list of boardsStore.currentBoard?.lists || []) {
    map[list.id] = list.name
  }
  return map
})

const isSubtaskDone = (sub) => DONE_LIST_NAMES.includes(listNameById.value[sub.list_id])
const subtaskDoneCount = computed(() => subtasks.value.filter(isSubtaskDone).length)

const doneList = computed(() =>
  (boardsStore.currentBoard?.lists || []).find(list => DONE_LIST_NAMES.includes(list.name))
)
const firstList = computed(() => (boardsStore.currentBoard?.lists || [])[0])

const loadSubtasks = async (taskId) => {
  subtasks.value = await tasksStore.fetchSubtasks(taskId)
}

onMounted(async () => {
  await boardsStore.fetchBoard(route.params.id)
})

const getColumnClass = (index) => {
  const classes = ['kanban-column-todo', 'kanban-column-progress', 'kanban-column-done']
  return classes[index] || 'kanban-column'
}

// Legacy imports stored metadata at the start of some descriptions
// ("Categoria: X" / "Dono sugerido...: Y"). When the category matches
// one of the task's labels — which render as chips on the card — strip
// the dump so the card shows only the real description text.
const cardDescription = (task) => {
  let desc = (task.description || '').trim()
  if (!desc) return ''
  const labelNames = (task.labels || []).map(l => (l.name || '').toLowerCase())
  const catMatch = desc.match(/^Categoria:\s*(.+?)(?=\s+Dono sugerido|\s*[.\n]|$)/i)
  if (catMatch && labelNames.includes(catMatch[1].trim().toLowerCase())) {
    let rest = desc.slice(catMatch[0].length)
    const ownerMatch = rest.match(/^\s*Dono sugerido[^:]*:\s*.+?(?=[.\n]|$)/i)
    if (ownerMatch) rest = rest.slice(ownerMatch[0].length)
    desc = rest.replace(/^[\s.:;-]+/, '').trim()
  }
  return desc
}

const filteredLists = computed(() => {
  if (!boardsStore.currentBoard?.lists) return []
  
  return boardsStore.currentBoard.lists.map(list => ({
    ...list,
    // The board shows top-level (principal) tasks only; subtasks live
    // inside their parent (detail view) with a progress indicator.
    tasks: (list.tasks || []).filter(task => {
      if (task.parent_id) return false
      const matchesSearch = !searchQuery.value ||
        task.title.toLowerCase().includes(searchQuery.value.toLowerCase()) ||
        task.description?.toLowerCase().includes(searchQuery.value.toLowerCase())

      const matchesPriority = !filters.value.priority || task.priority === filters.value.priority

      return matchesSearch && matchesPriority
    }).map(task => ({ ...task, displayDescription: cardDescription(task) }))
  }))
})

const openNewTaskModal = (listId) => {
  newTask.value = { title: '', description: '', priority: 'medium', list_id: listId }
  showTaskModal.value = true
}

const handleCreateTask = async () => {
  const result = await tasksStore.createTask(newTask.value)
  if (result) {
    showTaskModal.value = false
    toast.success(t('toast.taskCreated'))
    await boardsStore.fetchBoard(route.params.id)
  }
}

const handleTaskClick = async (task) => {
  selectedTask.value = await tasksStore.fetchTask(task.id)
  subtasks.value = []
  newSubtaskTitle.value = ''
  subtasksOpen.value = true
  if (selectedTask.value && !selectedTask.value.parent_id) {
    await loadSubtasks(task.id)
  }
}

const handleCreateSubtask = async () => {
  if (!selectedTask.value || !newSubtaskTitle.value.trim()) return
  const created = await tasksStore.createTask({
    title: newSubtaskTitle.value.trim(),
    list_id: selectedTask.value.list_id,
    parent_id: selectedTask.value.id,
    priority: 'medium'
  })
  if (created) {
    newSubtaskTitle.value = ''
    await loadSubtasks(selectedTask.value.id)
    await boardsStore.fetchBoard(route.params.id)
  }
}

const toggleSubtaskDone = async (sub) => {
  const target = isSubtaskDone(sub) ? firstList.value : doneList.value
  if (!target) return
  await tasksStore.moveTask(sub.id, target.id, 0)
  if (selectedTask.value) {
    await loadSubtasks(selectedTask.value.id)
  }
  await boardsStore.fetchBoard(route.params.id)
}

const closeTaskDetail = () => {
  selectedTask.value = null
}

const handleUpdateTask = async () => {
  if (selectedTask.value) {
    await tasksStore.updateTask(selectedTask.value.id, {
      title: selectedTask.value.title,
      description: selectedTask.value.description,
      priority: selectedTask.value.priority
    })
    toast.success(t('toast.taskUpdated'))
    closeTaskDetail()
    await boardsStore.fetchBoard(route.params.id)
  }
}

const handleDeleteTask = async (taskId) => {
  if (confirm(t('tasks.deleteConfirm'))) {
    await tasksStore.deleteTask(taskId)
    toast.success(t('toast.taskDeleted'))
    selectedTask.value = null
    await boardsStore.fetchBoard(route.params.id)
  }
}

const onTaskMove = async (evt, listId) => {
  if (evt.added || evt.moved) {
    const task = evt.added?.element || evt.moved?.element
    const newIndex = evt.added?.newIndex ?? evt.moved?.newIndex
    await tasksStore.moveTask(task.id, listId, newIndex)
    toast.success(t('toast.taskMoved'))
    await boardsStore.fetchBoard(route.params.id)
  }
}
</script>

<template>
  <div class="flex flex-col h-[calc(100vh-8rem)]">
    <div v-if="boardsStore.loading" class="flex gap-4 flex-1 min-h-0" aria-busy="true">
      <div v-for="i in 4" :key="i" class="kanban-column" aria-hidden="true">
        <SkeletonLoader type="title" class="mb-4" />
        <SkeletonLoader type="card" />
        <SkeletonLoader type="card" class="mt-3" />
      </div>
    </div>

    <template v-else-if="boardsStore.currentBoard">
      <div class="mb-6 flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
        <div>
          <RouterLink 
            :to="`/projects/${boardsStore.currentBoard.project_id}`" 
            class="text-sm text-gray-500 dark:text-gray-400 hover:text-gray-700 dark:hover:text-gray-300 flex items-center mb-2 transition-colors"
          >
            <ChevronLeft :size="16" class="mr-1" />
            {{ t('common.back') }}
          </RouterLink>
          <h1 class="text-2xl font-bold text-gray-900 dark:text-white">{{ boardsStore.currentBoard.name }}</h1>
        </div>
        
        <div class="flex items-center gap-3">
          <SearchBar v-model="searchQuery" class="w-64" />
          <FilterDropdown v-model="filters" />
        </div>
      </div>

      <div class="flex gap-4 overflow-x-auto pb-4 flex-1 min-h-0 min-w-0 scrollbar-thin">
        <div 
          v-for="(list, index) in filteredLists" 
          :key="list.id" 
          :class="getColumnClass(index)"
        >
          <div class="flex items-center justify-between mb-4">
            <h3 class="font-semibold text-gray-700 dark:text-gray-300">{{ list.name }}</h3>
            <span class="text-sm text-gray-500 dark:text-gray-400 bg-gray-200 dark:bg-dark-600 px-2 py-0.5 rounded-full">
              {{ list.tasks?.length || 0 }}
            </span>
          </div>
          
          <draggable
            :list="list.tasks || []"
            group="tasks"
            item-key="id"
            class="space-y-3 min-h-[200px]"
            ghost-class="opacity-50"
            drag-class="shadow-2xl rotate-2"
            @change="(evt) => onTaskMove(evt, list.id)"
          >
            <template #item="{ element: task }">
              <div 
                @click="handleTaskClick(task)" 
                class="task-card group animate-fade-in"
              >
                <div class="flex items-start justify-between">
                  <h4 class="font-medium text-gray-900 dark:text-white text-sm">
                    {{ task.title }}
                  </h4>
                </div>
                <div v-if="task.labels?.length" class="flex flex-wrap gap-1 mt-2">
                  <span
                    v-for="label in task.labels"
                    :key="label.id"
                    class="inline-flex items-center px-1.5 py-0.5 rounded text-[10px] font-medium border"
                    :style="{ backgroundColor: (label.color || '#737373') + '26', color: label.color || '#737373', borderColor: (label.color || '#737373') + '55' }"
                  >
                    {{ label.name }}
                  </span>
                </div>
                <p v-if="task.displayDescription" class="text-xs text-gray-500 dark:text-gray-400 mt-1 line-clamp-2">
                  {{ task.displayDescription }}
                </p>
                <div class="flex items-center justify-between mt-3">
                  <TaskPriorityBadge :priority="task.priority" size="xs" />
                  <div v-if="task.assignees?.length" class="flex -space-x-1">
                    <UserAvatar
                      v-for="assignee in task.assignees.slice(0, 3)"
                      :key="assignee.id"
                      :user="assignee"
                      size="xs"
                    />
                  </div>
                </div>
                <div v-if="task.subtask_total > 0" class="mt-3">
                  <div class="flex items-center gap-2 text-xs text-gray-500 dark:text-gray-400">
                    <ListChecks :size="14" class="shrink-0" />
                    <span>{{ task.subtask_done }}/{{ task.subtask_total }}</span>
                    <div class="flex-1 h-1.5 bg-gray-200 dark:bg-dark-700 rounded-full overflow-hidden">
                      <div
                        class="h-full bg-primary-500 rounded-full transition-all"
                        :style="{ width: `${(task.subtask_done / task.subtask_total) * 100}%` }"
                      ></div>
                    </div>
                  </div>
                </div>
              </div>
            </template>
          </draggable>

          <button 
            @click="openNewTaskModal(list.id)" 
            class="w-full mt-3 py-2 text-sm text-gray-500 dark:text-gray-400 hover:text-gray-700 dark:hover:text-gray-300 hover:bg-gray-200 dark:hover:bg-dark-600 rounded-lg transition-colors flex items-center justify-center group"
          >
            <Plus :size="16" class="mr-1 group-hover:scale-110 transition-transform" />
            {{ t('tasks.addTask') }}
          </button>
        </div>
      </div>
    </template>

    <BaseModal :show="showTaskModal" :title="t('tasks.newTask')" @close="showTaskModal = false">
      <form @submit.prevent="handleCreateTask" class="p-6 space-y-4">
        <div>
          <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1">{{ t('tasks.taskTitle') }}</label>
          <input v-model="newTask.title" type="text" required class="input" :placeholder="t('tasks.taskTitle')" />
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1">{{ t('tasks.taskDescription') }}</label>
          <textarea v-model="newTask.description" rows="3" class="input" :placeholder="t('tasks.taskDescription')"></textarea>
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1">{{ t('tasks.priority') }}</label>
          <select v-model="newTask.priority" class="input">
            <option value="low">{{ t('tasks.priorities.low') }}</option>
            <option value="medium">{{ t('tasks.priorities.medium') }}</option>
            <option value="high">{{ t('tasks.priorities.high') }}</option>
            <option value="urgent">{{ t('tasks.priorities.urgent') }}</option>
          </select>
        </div>
        <div class="flex justify-end space-x-3 pt-4">
          <button type="button" @click="showTaskModal = false" class="btn-secondary">{{ t('common.cancel') }}</button>
          <button type="submit" :disabled="tasksStore.loading" class="btn-primary">{{ t('common.create') }}</button>
        </div>
      </form>
    </BaseModal>

    <BaseModal :show="!!selectedTask" :title="t('tasks.taskDetails')" @close="closeTaskDetail">
      <div v-if="selectedTask" class="p-6 space-y-4">
        <div>
          <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1">{{ t('tasks.taskTitle') }}</label>
          <input v-model="selectedTask.title" type="text" class="input" />
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1">{{ t('tasks.taskDescription') }}</label>
          <textarea v-model="selectedTask.description" rows="7" class="input"></textarea>
        </div>
        <div class="grid grid-cols-2 gap-4">
          <div>
            <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1">{{ t('tasks.column') }}</label>
            <p class="text-sm text-gray-800 dark:text-gray-200">{{ listNameById[selectedTask.list_id] || '—' }}</p>
          </div>
          <div v-if="selectedTask.due_date">
            <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1">{{ t('tasks.dueDate') }}</label>
            <DueDateBadge :date="selectedTask.due_date" />
          </div>
          <div v-if="selectedTask.assignees?.length" class="col-span-2">
            <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1">{{ t('tasks.assignees') }}</label>
            <div class="flex flex-wrap gap-x-3 gap-y-1.5">
              <span v-for="assignee in selectedTask.assignees" :key="assignee.id" class="inline-flex items-center gap-1.5 text-sm text-gray-800 dark:text-gray-200">
                <UserAvatar :user="assignee" size="xs" />
                {{ assignee.name }}
              </span>
            </div>
          </div>
          <div v-if="selectedTask.labels?.length" class="col-span-2">
            <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1">{{ t('tasks.labels') }}</label>
            <div class="flex flex-wrap gap-1">
              <span
                v-for="label in selectedTask.labels"
                :key="label.id"
                class="inline-flex items-center px-1.5 py-0.5 rounded text-[10px] font-medium border"
                :style="{ backgroundColor: (label.color || '#737373') + '26', color: label.color || '#737373', borderColor: (label.color || '#737373') + '55' }"
              >
                {{ label.name }}
              </span>
            </div>
          </div>
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1">{{ t('tasks.priority') }}</label>
          <select v-model="selectedTask.priority" class="input">
            <option value="low">{{ t('tasks.priorities.low') }}</option>
            <option value="medium">{{ t('tasks.priorities.medium') }}</option>
            <option value="high">{{ t('tasks.priorities.high') }}</option>
            <option value="urgent">{{ t('tasks.priorities.urgent') }}</option>
          </select>
        </div>
        <div v-if="!selectedTask.parent_id" class="border-t border-gray-200 dark:border-dark-600 pt-4">
          <button
            type="button"
            @click="subtasksOpen = !subtasksOpen"
            class="flex items-center gap-2 text-sm font-medium text-gray-700 dark:text-gray-300"
          >
            <ChevronDown v-if="subtasksOpen" :size="16" />
            <ChevronRight v-else :size="16" />
            {{ t('tasks.subtasks') }}
            <span class="text-xs font-normal text-gray-500 dark:text-gray-400">
              {{ t('tasks.subtasksProgress', { done: subtaskDoneCount, total: subtasks.length }) }}
            </span>
          </button>
          <div v-if="subtasksOpen" class="mt-3 space-y-2">
            <p v-if="!subtasks.length" class="text-xs text-gray-500 dark:text-gray-400">{{ t('tasks.noSubtasks') }}</p>
            <div
              v-for="sub in subtasks"
              :key="sub.id"
              class="flex items-center gap-2 px-3 py-2 rounded-lg bg-gray-50 dark:bg-dark-700 hover:bg-gray-100 dark:hover:bg-dark-600 transition-colors"
            >
              <button type="button" @click="toggleSubtaskDone(sub)" class="shrink-0" :title="t('tasks.subtasks')">
                <CheckCircle2 v-if="isSubtaskDone(sub)" :size="18" class="text-primary-500" />
                <Circle v-else :size="18" class="text-gray-400" />
              </button>
              <button
                type="button"
                @click="handleTaskClick(sub)"
                class="flex-1 text-left text-sm text-gray-800 dark:text-gray-200 truncate"
                :class="{ 'line-through text-gray-400 dark:text-gray-500': isSubtaskDone(sub) }"
              >
                {{ sub.title }}
              </button>
              <TaskPriorityBadge :priority="sub.priority" size="xs" />
            </div>
            <form @submit.prevent="handleCreateSubtask" class="flex gap-2 pt-1">
              <input
                v-model="newSubtaskTitle"
                type="text"
                class="input flex-1"
                :placeholder="t('tasks.subtaskTitle')"
              />
              <button type="submit" class="btn-secondary flex items-center gap-1 whitespace-nowrap">
                <Plus :size="14" />
                {{ t('tasks.addSubtask') }}
              </button>
            </form>
          </div>
        </div>
        <div class="flex justify-between pt-4">
          <button @click="handleDeleteTask(selectedTask.id)" class="btn-danger">{{ t('common.delete') }}</button>
          <div class="space-x-3">
            <button @click="closeTaskDetail" class="btn-secondary">{{ t('common.cancel') }}</button>
            <button @click="handleUpdateTask" class="btn-primary">{{ t('common.save') }}</button>
          </div>
        </div>
      </div>
    </BaseModal>
  </div>
</template>
