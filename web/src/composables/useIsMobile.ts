import { onBeforeUnmount, onMounted, ref } from 'vue'

// 响应式判断是否手机宽度（<768px），供各页面切换「表格 / 卡片列表」
export function useIsMobile(breakpoint = 768) {
  const isMobile = ref(false)
  const update = () => {
    isMobile.value = window.innerWidth < breakpoint
  }
  onMounted(() => {
    update()
    window.addEventListener('resize', update, { passive: true })
  })
  onBeforeUnmount(() => window.removeEventListener('resize', update))
  return isMobile
}
