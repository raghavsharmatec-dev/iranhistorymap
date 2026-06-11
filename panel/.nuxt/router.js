import Vue from 'vue'
import Router from 'vue-router'
import { normalizeURL, decode } from 'ufo'
import { interopDefault } from './utils'
import scrollBehavior from './router.scrollBehavior.js'

const _2305df88 = () => interopDefault(import('..\\pages\\backup\\index.vue' /* webpackChunkName: "pages/backup/index" */))
const _b0d147d4 = () => interopDefault(import('..\\pages\\comments\\index.vue' /* webpackChunkName: "pages/comments/index" */))
const _3e1b668a = () => interopDefault(import('..\\pages\\donate\\index.vue' /* webpackChunkName: "pages/donate/index" */))
const _17dcc7d1 = () => interopDefault(import('..\\pages\\events\\index.vue' /* webpackChunkName: "pages/events/index" */))
const _6b2f80b8 = () => interopDefault(import('..\\pages\\gallery\\index.vue' /* webpackChunkName: "pages/gallery/index" */))
const _add07f26 = () => interopDefault(import('..\\pages\\roles\\index.vue' /* webpackChunkName: "pages/roles/index" */))
const _d4c474ca = () => interopDefault(import('..\\pages\\settings.vue' /* webpackChunkName: "pages/settings" */))
const _3c5d4335 = () => interopDefault(import('..\\pages\\story\\index.vue' /* webpackChunkName: "pages/story/index" */))
const _211efcd1 = () => interopDefault(import('..\\pages\\tags\\index.vue' /* webpackChunkName: "pages/tags/index" */))
const _52c6e203 = () => interopDefault(import('..\\pages\\tickets\\index.vue' /* webpackChunkName: "pages/tickets/index" */))
const _7644c931 = () => interopDefault(import('..\\pages\\types\\index.vue' /* webpackChunkName: "pages/types/index" */))
const _997ddd7a = () => interopDefault(import('..\\pages\\user.vue' /* webpackChunkName: "pages/user" */))
const _b65c577c = () => interopDefault(import('..\\pages\\users\\index.vue' /* webpackChunkName: "pages/users/index" */))
const _4a2ca1ea = () => interopDefault(import('..\\pages\\auth\\forget-password.vue' /* webpackChunkName: "pages/auth/forget-password" */))
const _a652920e = () => interopDefault(import('..\\pages\\auth\\login.vue' /* webpackChunkName: "pages/auth/login" */))
const _5b003cf9 = () => interopDefault(import('..\\pages\\auth\\reset-password.vue' /* webpackChunkName: "pages/auth/reset-password" */))
const _3a5a1538 = () => interopDefault(import('..\\pages\\auth\\signup.vue' /* webpackChunkName: "pages/auth/signup" */))
const _ecc4b136 = () => interopDefault(import('..\\pages\\comments\\add.vue' /* webpackChunkName: "pages/comments/add" */))
const _5b9e7440 = () => interopDefault(import('..\\pages\\events\\add.vue' /* webpackChunkName: "pages/events/add" */))
const _67c9357c = () => interopDefault(import('..\\pages\\roles\\add.vue' /* webpackChunkName: "pages/roles/add" */))
const _52a0ca44 = () => interopDefault(import('..\\pages\\story\\add.vue' /* webpackChunkName: "pages/story/add" */))
const _407c3ae0 = () => interopDefault(import('..\\pages\\tags\\add.vue' /* webpackChunkName: "pages/tags/add" */))
const _c92cc180 = () => interopDefault(import('..\\pages\\types\\add.vue' /* webpackChunkName: "pages/types/add" */))
const _70ec8a79 = () => interopDefault(import('..\\pages\\events\\_id.vue' /* webpackChunkName: "pages/events/_id" */))
const _0684fa15 = () => interopDefault(import('..\\pages\\roles\\_id.vue' /* webpackChunkName: "pages/roles/_id" */))
const _1d46e246 = () => interopDefault(import('..\\pages\\story\\_id.vue' /* webpackChunkName: "pages/story/_id" */))
const _4190010e = () => interopDefault(import('..\\pages\\tags\\_id.vue' /* webpackChunkName: "pages/tags/_id" */))
const _3a2563d9 = () => interopDefault(import('..\\pages\\types\\_id.vue' /* webpackChunkName: "pages/types/_id" */))
const _802801ac = () => interopDefault(import('..\\pages\\users\\_id.vue' /* webpackChunkName: "pages/users/_id" */))
const _7322de0a = () => interopDefault(import('..\\pages\\index.vue' /* webpackChunkName: "pages/index" */))

const emptyFn = () => {}

Vue.use(Router)

export const routerOptions = {
  mode: 'history',
  base: '/',
  linkActiveClass: 'nuxt-link-active',
  linkExactActiveClass: 'nuxt-link-exact-active',
  scrollBehavior,

  routes: [{
    path: "/backup",
    component: _2305df88,
    name: "backup"
  }, {
    path: "/comments",
    component: _b0d147d4,
    name: "comments"
  }, {
    path: "/donate",
    component: _3e1b668a,
    name: "donate"
  }, {
    path: "/events",
    component: _17dcc7d1,
    name: "events"
  }, {
    path: "/gallery",
    component: _6b2f80b8,
    name: "gallery"
  }, {
    path: "/roles",
    component: _add07f26,
    name: "roles"
  }, {
    path: "/settings",
    component: _d4c474ca,
    name: "settings"
  }, {
    path: "/story",
    component: _3c5d4335,
    name: "story"
  }, {
    path: "/tags",
    component: _211efcd1,
    name: "tags"
  }, {
    path: "/tickets",
    component: _52c6e203,
    name: "tickets"
  }, {
    path: "/types",
    component: _7644c931,
    name: "types"
  }, {
    path: "/user",
    component: _997ddd7a,
    name: "user"
  }, {
    path: "/users",
    component: _b65c577c,
    name: "users"
  }, {
    path: "/auth/forget-password",
    component: _4a2ca1ea,
    name: "auth-forget-password"
  }, {
    path: "/auth/login",
    component: _a652920e,
    name: "auth-login"
  }, {
    path: "/auth/reset-password",
    component: _5b003cf9,
    name: "auth-reset-password"
  }, {
    path: "/auth/signup",
    component: _3a5a1538,
    name: "auth-signup"
  }, {
    path: "/comments/add",
    component: _ecc4b136,
    name: "comments-add"
  }, {
    path: "/events/add",
    component: _5b9e7440,
    name: "events-add"
  }, {
    path: "/roles/add",
    component: _67c9357c,
    name: "roles-add"
  }, {
    path: "/story/add",
    component: _52a0ca44,
    name: "story-add"
  }, {
    path: "/tags/add",
    component: _407c3ae0,
    name: "tags-add"
  }, {
    path: "/types/add",
    component: _c92cc180,
    name: "types-add"
  }, {
    path: "/events/:id",
    component: _70ec8a79,
    name: "events-id"
  }, {
    path: "/roles/:id",
    component: _0684fa15,
    name: "roles-id"
  }, {
    path: "/story/:id",
    component: _1d46e246,
    name: "story-id"
  }, {
    path: "/tags/:id",
    component: _4190010e,
    name: "tags-id"
  }, {
    path: "/types/:id",
    component: _3a2563d9,
    name: "types-id"
  }, {
    path: "/users/:id",
    component: _802801ac,
    name: "users-id"
  }, {
    path: "/",
    component: _7322de0a,
    name: "index"
  }],

  fallback: false
}

export function createRouter (ssrContext, config) {
  const base = (config._app && config._app.basePath) || routerOptions.base
  const router = new Router({ ...routerOptions, base  })

  // TODO: remove in Nuxt 3
  const originalPush = router.push
  router.push = function push (location, onComplete = emptyFn, onAbort) {
    return originalPush.call(this, location, onComplete, onAbort)
  }

  const resolve = router.resolve.bind(router)
  router.resolve = (to, current, append) => {
    if (typeof to === 'string') {
      to = normalizeURL(to)
    }
    return resolve(to, current, append)
  }

  return router
}
