export const state = () => ({
    user: {},

});

export const mutations = {

    setPhone(state, payload) {
        state.user.phone = payload.phone;
        console.log(payload, "payload")
    },
    login(state, payload) {
        state.user = payload.user;
        state.user.token = payload.token;
        console.log(payload, "payload1")

        localStorage.user = JSON.stringify(state.user)
    },

    loadUser(state, payload) {
        state.user = payload;
        console.log(payload, "payload2")

    },
    logout(state, payload) {
        state.user = {};
        localStorage.user = JSON.stringify(state.user)
    },
    setpaths(state, payload) {
        state.pageRoutesName = payload;
    }


};
export const getters = {
    getUser(state) {
        return state.user
    },
    userIsAdmin(state) {
        return state.user.role ? state.user.role.super : false;
    },
    getRole(state) {
        return state.user.role;
    },

};