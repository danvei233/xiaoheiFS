import type { Theme } from 'vitepress'
import { useRoute } from 'vitepress'
import { nextTick, onMounted, watch } from 'vue'
import DefaultTheme from 'vitepress/theme'
import mediumZoom from 'medium-zoom'
import './guide.css'

export default {
  extends: DefaultTheme,
  setup() {
    const route = useRoute()
    onMounted(() => {
      const zoom = mediumZoom({ background: 'var(--vp-c-bg)', margin: 12 })
      watch(() => route.path, async () => {
        zoom.detach()
        await nextTick()
        zoom.attach('.vp-doc img')
      }, { immediate: true, flush: 'post' })
    })
  }
} satisfies Theme
