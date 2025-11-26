<script setup lang="ts">
const props = defineProps<{
  message: string
  type?: 'success' | 'error' | 'warning' | 'info'
  show: boolean
}>()

const emit = defineEmits(['close'])

const bgColor = computed(() => {
  switch (props.type) {
    case 'success': return 'bg-green-500'
    case 'error': return 'bg-red-500'
    case 'warning': return 'bg-yellow-500'
    default: return 'bg-blue-500'
  }
})

watch(() => props.show, (val) => {
  if (val) {
    setTimeout(() => emit('close'), 3000)
  }
})
</script>

<template>
  <Transition name="toast">
    <div v-if="show" class="fixed top-4 right-4 z-50">
      <div :class="[bgColor, 'text-white px-6 py-3 rounded-lg shadow-lg flex items-center gap-2']">
        <span>{{ message }}</span>
        <button @click="$emit('close')" class="ml-2 hover:opacity-80">×</button>
      </div>
    </div>
  </Transition>
</template>

<style scoped>
.toast-enter-active,
.toast-leave-active {
  transition: all 0.3s ease;
}
.toast-enter-from,
.toast-leave-to {
  opacity: 0;
  transform: translateX(100px);
}
</style>
