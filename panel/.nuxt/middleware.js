const middleware = {}

middleware['access-page'] = require('..\\middleware\\access-page.js')
middleware['access-page'] = middleware['access-page'].default || middleware['access-page']

middleware['auth'] = require('..\\middleware\\auth.js')
middleware['auth'] = middleware['auth'].default || middleware['auth']

export default middleware
