import { createApp } from 'vue'
import { createPinia } from 'pinia'
import { ElButton, ElTag, ElEmpty } from 'element-plus'
import 'element-plus/es/components/button/style/css'
import 'element-plus/es/components/tag/style/css'
import 'element-plus/es/components/empty/style/css'
import App from './App.vue'
import { router } from './router'
import './style.css'

const app = createApp(App)
app.use(createPinia())
app.use(router)
app.use(ElButton)
app.use(ElTag)
app.use(ElEmpty)
app.mount('#app')
