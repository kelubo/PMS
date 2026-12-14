import { createRouter, createWebHistory } from 'vue-router'
import store from '../store'
import Login from '../views/Login.vue'
import Layout from '../views/Layout.vue'
import Dashboard from '../views/Dashboard.vue'
import Projects from '../views/Projects.vue'

const router = createRouter({
  history: createWebHistory('/pms/'),
  routes: [
    { path: '/login', name: 'login', component: Login, meta: { public: true } },
    {
      path: '/',
      component: Layout,
      redirect: '/dashboard',
      children: [
        { path: 'dashboard', name: 'dashboard', component: Dashboard, meta: { title: '概览' } },
        { path: 'projects', name: 'projects', component: Projects, meta: { title: '项目档案' } }
      ]
    }
  ]
})

router.beforeEach((to, from, next) => {
  if (to.meta.public || store.getters.isAuthenticated) {
    next()
  } else {
    next({ path: '/login', query: { redirect: to.fullPath } })
  }
})

export default router
