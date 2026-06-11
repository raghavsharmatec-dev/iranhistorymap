export const state = () => ({
    loading: true,
    loadingText: "",
    token: null,
    aboutPageInformation: "",
    searchBoxShow: false,
    filterBoxShow: false,
    typesList: [],
    selectedFilterList: [],
    themeIsDark: true,
});

export const mutations = {
    setLoading(state, payload) {
        state.loading = payload.loading;
        state.loadingText = payload.text;
    },
    setToken(state, token) {
        state.token = token;
        localStorage.setItem("iranhistorymap", token);
    },
    signout(state) {
        state.token = null;
    },
    SET_ABOUT_DATA(state, data) {
        state.aboutPageInformation = data;
    },
    SET_SEARCH_BOX_SHOW(state, data) {
        state.searchBoxShow = data;
    },
    SET_FILTER_BOX_SHOW(state, data) {
        state.filterBoxShow = data;
    },
    SET_TYPES_LIST(state, data) {
        state.typesList = data;
    },
    SET_SELECTED_FILTER_LIST(state, data) {
        state.selectedFilterList = data;
    },
    TOGGLE_THEME(state) {
        state.themeIsDark = !state.themeIsDark;
    }
};
export const getters = {
    getToken(state) {
        return state.token;
    },
    getAboutPageInformation(state) {
        if (state.aboutPageInformation && state.aboutPageInformation.content_eng)
            return state.aboutPageInformation.content_eng;
    },
    getSearchBoxShow(state) {
        return state.searchBoxShow;
    },
    getFilterBoxShow(state) {
        return state.filterBoxShow;
    },
    getTypesList(state) {
        return state.typesList.filter(e => e.name_eng.toLowerCase() != 'about' && e.name_eng.toLowerCase() != 'overview');
    },
    getSelectedFilterTypesList(state) {
        return state.selectedFilterList;
    },
    getThemeIsDark(state) {
        return state.themeIsDark;
    }
};
export const actions = {
    setToken({ commit }, val) {
        commit("setToken", val)
    },
    signout({ commit }) {
        commit("signout");
    },
    setAboutData({ commit }, data) {
        commit("SET_ABOUT_DATA", data)
    },
    setSelectedFilterList({ commit }, data) {
        commit("SET_SELECTED_FILTER_LIST", data);
    },
    async autoLogin({ commit, getters }) {
        try {
            console.log("called");
            const token = localStorage.getItem("iranhistorymap");
            if (token != 'null') {
                let config = {
                    headers: {
                        Authorization: (`Bearer ${token}`)
                    },
                };
                commit("setToken", token)
                const response = await this.$axios.get("/v1/profiles", config);
                return response;
            }

        } catch (error) {
            localStorage.setItem("iranhistorymap", null);
            throw (error)
        }

    }
}