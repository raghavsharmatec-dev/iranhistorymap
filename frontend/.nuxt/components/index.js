import { wrapFunctional } from './utils'

export { default as CommentBox } from '../..\\components\\commentBox.vue'
export { default as FilterBox } from '../..\\components\\filterBox.vue'
export { default as IHMGrid } from '../..\\components\\IHM-Grid.vue'
export { default as Login } from '../..\\components\\login.vue'
export { default as Logo } from '../..\\components\\Logo.vue'
export { default as SearchBox } from '../..\\components\\searchBox.vue'
export { default as Signup } from '../..\\components\\signup.vue'

export const LazyCommentBox = import('../..\\components\\commentBox.vue' /* webpackChunkName: "components/comment-box" */).then(c => wrapFunctional(c.default || c))
export const LazyFilterBox = import('../..\\components\\filterBox.vue' /* webpackChunkName: "components/filter-box" */).then(c => wrapFunctional(c.default || c))
export const LazyIHMGrid = import('../..\\components\\IHM-Grid.vue' /* webpackChunkName: "components/i-h-m-grid" */).then(c => wrapFunctional(c.default || c))
export const LazyLogin = import('../..\\components\\login.vue' /* webpackChunkName: "components/login" */).then(c => wrapFunctional(c.default || c))
export const LazyLogo = import('../..\\components\\Logo.vue' /* webpackChunkName: "components/logo" */).then(c => wrapFunctional(c.default || c))
export const LazySearchBox = import('../..\\components\\searchBox.vue' /* webpackChunkName: "components/search-box" */).then(c => wrapFunctional(c.default || c))
export const LazySignup = import('../..\\components\\signup.vue' /* webpackChunkName: "components/signup" */).then(c => wrapFunctional(c.default || c))
