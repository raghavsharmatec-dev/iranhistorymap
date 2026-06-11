import { wrapFunctional } from './utils'

export { default as Alert } from '../..\\components\\Alert.vue'
export { default as Button } from '../..\\components\\Button.vue'
export { default as CommentBox } from '../..\\components\\CommentBox.vue'
export { default as Gallery } from '../..\\components\\Gallery.vue'
export { default as Input } from '../..\\components\\Input.vue'
export { default as Logo } from '../..\\components\\Logo.vue'
export { default as Preload } from '../..\\components\\Preload.vue'
export { default as Table } from '../..\\components\\Table.vue'

export const LazyAlert = import('../..\\components\\Alert.vue' /* webpackChunkName: "components/alert" */).then(c => wrapFunctional(c.default || c))
export const LazyButton = import('../..\\components\\Button.vue' /* webpackChunkName: "components/button" */).then(c => wrapFunctional(c.default || c))
export const LazyCommentBox = import('../..\\components\\CommentBox.vue' /* webpackChunkName: "components/comment-box" */).then(c => wrapFunctional(c.default || c))
export const LazyGallery = import('../..\\components\\Gallery.vue' /* webpackChunkName: "components/gallery" */).then(c => wrapFunctional(c.default || c))
export const LazyInput = import('../..\\components\\Input.vue' /* webpackChunkName: "components/input" */).then(c => wrapFunctional(c.default || c))
export const LazyLogo = import('../..\\components\\Logo.vue' /* webpackChunkName: "components/logo" */).then(c => wrapFunctional(c.default || c))
export const LazyPreload = import('../..\\components\\Preload.vue' /* webpackChunkName: "components/preload" */).then(c => wrapFunctional(c.default || c))
export const LazyTable = import('../..\\components\\Table.vue' /* webpackChunkName: "components/table" */).then(c => wrapFunctional(c.default || c))
