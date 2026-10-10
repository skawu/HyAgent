import { createRouter, createWebHashHistory } from 'vue-router'
import { defineComponent, h } from 'vue'

const Placeholder = defineComponent({
  name: 'WorkbenchRouteViewport',
  setup() {
    return () => h('div', { class: 'route-anchor' })
  },
})
export const router = createRouter({
  history: createWebHashHistory(),
  routes: [
    { path: '/', redirect: '/goal' },
    ...['product', 'goal', 'work', 'attention', 'evidence', 'resources'].map(name => ({
      path: '/' + name, component: Placeholder, name,
    })),
    { path: '/:pathMatch(.*)*', redirect: '/goal' },
  ],
})
