import { createRouter, createWebHistory } from 'vue-router'

const routes = [
  { path: '/', name: 'home', component: () => import('./views/Home.vue'), meta: { title: '首页' } },
  { path: '/topic/:id', name: 'topic', component: () => import('./views/Topic.vue'), meta: { title: '知识点精讲' } },
  { path: '/subject/:id', name: 'subject', component: () => import('./views/Subject.vue'), meta: { title: '学科知识' } },
  { path: '/c/:id', name: 'grade', component: () => import('./views/Grade.vue'), meta: { title: '年级专题' } },
  { path: '/search', name: 'search', component: () => import('./views/Search.vue'), meta: { title: '搜索' } },
  { path: '/quiz', name: 'quiz', component: () => import('./views/Quiz.vue'), meta: { title: '题库' } },
  { path: '/courses', name: 'courses', component: () => import('./views/Courses.vue'), meta: { title: '课程' } },
  { path: '/library', name: 'library', component: () => import('./views/Library.vue'), meta: { title: '学习资料' } },
  { path: '/library/:id', name: 'libraryDoc', component: () => import('./views/LibraryDoc.vue'), meta: { title: '资料详情' } },
  { path: '/tools', name: 'tools', component: () => import('./views/Tools.vue'), meta: { title: '学科工具' } },
  { path: '/vip', name: 'vip', component: () => import('./views/Vip.vue'), meta: { title: 'VIP 会员' } },
  { path: '/me', name: 'me', component: () => import('./views/Me.vue'), meta: { title: '我的' } },
  { path: '/login', name: 'login', component: () => import('./views/Login.vue'), meta: { title: '登录 / 注册' } },
  { path: '/welcome', name: 'welcome', component: () => import('./views/Welcome.vue'), meta: { title: '完善学习信息' } },
  { path: '/about', name: 'about', component: () => import('./views/About.vue'), meta: { title: '关于本站' } },
  { path: '/app', name: 'app', component: () => import('./views/AppDownload.vue'), meta: { title: '下载 APP' } },
  { path: '/messages', name: 'messages', component: () => import('./views/Messages.vue'), meta: { title: '消息中心' } },
  { path: '/wrongbook', name: 'wrongbook', component: () => import('./views/WrongBook.vue'), meta: { title: '错题本' } },
  { path: '/report', name: 'report', component: () => import('./views/StudyReport.vue'), meta: { title: '学习报告' } },
  {
    path: '/admin',
    component: () => import('./views/admin/Admin.vue'),
    meta: { title: '管理后台', admin: true },
    children: [
      { path: '', name: 'admin-dashboard', component: () => import('./views/admin/AdminDashboard.vue'), meta: { title: '概览', admin: true } },
      { path: 'users', name: 'admin-users', component: () => import('./views/admin/AdminUsers.vue'), meta: { title: '用户管理', admin: true } },
      { path: 'users/:id', name: 'admin-user', component: () => import('./views/admin/AdminUsers.vue'), meta: { title: '用户详情', admin: true } },
      { path: 'content/:tab', name: 'admin-content', component: () => import('./views/admin/AdminContent.vue'), meta: { title: '内容管理', admin: true } },
      { path: 'comments', name: 'admin-comments', component: () => import('./views/admin/AdminComments.vue'), meta: { title: '评论管理', admin: true } },
      { path: 'notices', name: 'admin-notices', component: () => import('./views/admin/AdminNotices.vue'), meta: { title: '公告与消息', admin: true } },
      { path: 'feedback', name: 'admin-feedback', component: () => import('./views/admin/AdminFeedback.vue'), meta: { title: '反馈与举报', admin: true } },
      { path: 'settings', name: 'admin-settings', component: () => import('./views/admin/AdminSettings.vue'), meta: { title: '站点设置', admin: true } },
      { path: 'logs', name: 'admin-logs', component: () => import('./views/admin/AdminLogs.vue'), meta: { title: '日志', admin: true } },
    ],
  },
  { path: '/:pathMatch(.*)*', name: 'notFound', component: () => import('./views/NotFound.vue'), meta: { title: '页面不存在' } },
]

const router = createRouter({
  history: createWebHistory(),
  routes,
  scrollBehavior(to, from, savedPosition) {
    if (savedPosition) return savedPosition
    if (to.hash) return { el: to.hash, behavior: 'smooth', top: 80 }
    return { top: 0 }
  },
})

router.afterEach((to) => {
  const base = '非正常学习'
  const t = to.meta && to.meta.title
  document.title = t && to.name !== 'home' ? `${t} · ${base}` : `${base} · 高中知识点精讲`
})

export default router
