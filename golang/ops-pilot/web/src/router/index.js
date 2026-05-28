import { createRouter, createWebHistory } from 'vue-router'
import Layout from '@/components/Layout.vue'
import Login from '@/views/login/index.vue'

const routes = [
  {
    path: '/login',
    name: 'Login',
    component: Login,
    meta: { title: '登录', requiresAuth: false }
  },
  {
    path: '/',
    component: Layout,
    redirect: '/dashboard',
    children: [
      {
        path: 'dashboard',
        name: 'Dashboard',
        component: () => import('@/views/dashboard/index.vue'),
        meta: { title: '控制台', icon: 'HomeFilled' }
      },
      {
        path: 'system/users',
        name: 'UserList',
        component: () => import('@/views/user/users.vue'),
        meta: { title: '用户管理', icon: 'User' }
      },
      {
        path: 'system/roles',
        name: 'RoleList',
        component: () => import('@/views/user/roles.vue'),
        meta: { title: '角色管理', icon: 'Key' }
      },
      {
        path: 'system/menus',
        name: 'MenuList',
        component: () => import('@/views/user/menus.vue'),
        meta: { title: '菜单管理', icon: 'Menu' }
      },
      {
        path: 'server/list',
        name: 'ServerList',
        component: () => import('@/views/server/list.vue'),
        meta: { title: '服务器列表', icon: 'Server' }
      },
      {
        path: 'k8s/clusters',
        name: 'K8sClusters',
        component: () => import('@/views/k8s/clusters.vue'),
        meta: { title: '集群管理', icon: 'Connection' }
      },
      {
        path: 'jenkins/configs',
        name: 'JenkinsConfigs',
        component: () => import('@/views/jenkins/configs.vue'),
        meta: { title: 'Jenkins管理', icon: 'Cpu' }
      },
      {
        path: 'monitor/rules',
        name: 'AlertRules',
        component: () => import('@/views/monitor/rules.vue'),
        meta: { title: '告警规则', icon: 'Warning' }
      },
      {
        path: 'monitor/alerts',
        name: 'AlertHistory',
        component: () => import('@/views/monitor/alerts.vue'),
        meta: { title: '告警历史', icon: 'Bell' }
      },
      {
        path: 'log/query',
        name: 'LogQuery',
        component: () => import('@/views/log/query.vue'),
        meta: { title: '日志查询', icon: 'Search' }
      }
    ]
  }
]

const router = createRouter({
  history: createWebHistory(),
  routes
})

// 路由守卫
router.beforeEach((to, from, next) => {
  const token = localStorage.getItem('token')

  if (to.meta.requiresAuth === false) {
    next()
    return
  }

  if (!token && to.path !== '/login') {
    next('/login')
    return
  }

  next()
})

export default router
