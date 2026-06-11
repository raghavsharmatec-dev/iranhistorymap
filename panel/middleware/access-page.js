export default function({ store, redirect, route }) {
    let role;
    setTimeout(() => {
        role = store.getters.getRole;
        console.log(store.state.user, "user in store")
            // console.log(role.actions, "hi");
        if (role && !role.super && role.actions && !role.actions.includes(route.name)) {
            return redirect({
                name: "index"
            })
        }
    }, 100);

}