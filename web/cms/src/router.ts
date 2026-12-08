import { createRouter, createWebHashHistory } from 'vue-router'

const routes = [
  { path: '/', redirect: '/articles' },
  { path: '/login', component: () => import('./views/LoginView.vue') },
  { path: '/articles', component: () => import('./views/ArticlesView.vue') },
  { path: '/articles/new', component: () => import('./views/ArticleEditorView.vue') },
  { path: '/articles/:id', component: () => import('./views/ArticleEditorView.vue') },
  { path: '/categories', component: () => import('./views/CategoriesView.vue') },
  { path: '/tags', component: () => import('./views/TagsView.vue') },
  { path: '/visitors', component: () => import('./views/VisitorsView.vue') },
  { path: '/settings', component: () => import('./views/SettingsView.vue') },
  { path: '/profile', component: () => import('./views/ProfileView.vue') },
]

export default createRouter({
  history: createWebHashHistory(),
  routes,
})
