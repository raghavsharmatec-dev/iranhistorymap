let access = {
  user: {
    "index": true,
  },
  admin: {
    "index": true,
  }
}

export default function ({store, redirect, route}) {

  // user exist
  if (!store.state.user.token) {
    if (!localStorage.user) {
      return redirect({name: 'auth-login'})
    } else {
      store.commit('loadUser', JSON.parse(localStorage.user));
      if (!store.state.user.token) {
        return redirect({name: 'auth-login'})
      }
    }
  }

  // user has access
  //if (!access[store.state.user.role][route.name]) {
    //return redirect({name: 'index'})
  //}
}
