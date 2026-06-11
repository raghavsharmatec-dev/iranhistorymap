<template>
  <div
    class="search-modal-container"
    :class="{ open: getShowBox, close: !getShowBox }"
  >
    <div class="modal-container-content">
      <span class="closeButton" @click="closeSearchBox">&#9746;</span>
      <div class="header"><h1>Filters</h1></div>
      <div class="types-contianer">
        <div
          class="type-item"
          v-for="type in getTypes"
          :key="type.id + 'filter type'"
          :class="[type.name_eng]"
          :style="{
            background: themeIsDark
              ? type.background_color_dark
              : type.background_color,
          }"
        >
          <label
            :for="type.name_eng + 'filter-radiof'"
            @click="setActiveClass($event, type.name_eng)"
            :ref="type.name_eng"
            :value="type.name_eng"
          >
          </label>
          <input
            type="checkbox"
            hidden
            :id="type.name_eng + 'filter-radiof'"
            :value="type.name_eng"
            v-model="typeSelected"
          />
          <img :src="'https://dev.iranhistorymap.com/' + type.icon" />
          <span>{{ type.name_eng }}</span>
        </div>
      </div>
    </div>
  </div>
</template>

<script>
export default {
  props: {
    showModal: {
      type: Boolean,
      default: false,
    },
  },
  data() {
    return {
      typeSelected: [],
    };
  },
  computed: {
    getShowBox() {
      return this.$store.getters["getFilterBoxShow"];
    },
    getTypes() {
      return this.$store.getters["getTypesList"];
    },
  },
  methods: {
    closeSearchBox() {
      this.$store.commit("SET_FILTER_BOX_SHOW", false);
      this.$store.dispatch("setSelectedFilterList", this.typeSelected);
    },
    setSelectedTypes() {
      this.$store.dispatch("setSelectedFilterList", this.typeSelected);
    },
    setActiveClass(event, id, add = false) {
      setTimeout(() => {
        let element = event.target.parentElement;
        if (this.typeSelected.includes(id)) {
          element.classList.add("active");
        } else {
          element.classList.remove("active");
        }
      }, 10);
    },
  },
  watch: {
    typeSelected(val) {},
  },
};
</script>

<style lang="scss" scoped>
.search-modal-container {
  position: fixed;
  top: 0;
  left: 0;
  width: 100vw;
  height: 100vh;
  background-color: #000000d6;
  z-index: 444444;
  transition: 0.5s;
  overflow: auto;
  &.open {
    opacity: 1;
  }
  &.close {
    opacity: 0;
    z-index: -555555;
  }
  & .closeButton {
    position: absolute;
    font-size: 45px;
    top: 19px;
    right: 19px;
    color: white;

    cursor: pointer;
    @media (max-width: 505px) {
      cursor: none;
    }
  }
  & .modal-container-content {
    position: relative;
    width: 75%;
    height: auto;
    display: block;
    background-color: #1f1d1d36;
    /* left: 50%; */
    transition: 0.5s;
    border-radius: 5px;
    padding: 0 20px;
    margin: 0 auto;
    min-height: 100%;

    @media (max-width: 505px) {
      width: 90vw;

      & * {
        cursor: none;
      }
    }

    & .result-list-container {
      & h1 {
        margin-bottom: 10px;
      }
    }
  }
  &.open {
    & .modal-container-content {
      // top: 50%;
      opacity: 1;
    }
  }
  &.close {
    & .modal-container-content {
      // top: -50%;
      opacity: 0;
    }
  }
  & .header {
    padding: 20px 0px;

    & h1 {
      text-align: center;
      margin: 10px auto;
      font-size: 30px;
    }
  }

  & .types-contianer {
    display: flex;
    justify-content: flex-start;
    align-items: center;
    flex-wrap: wrap;
    margin-top: 10vh;
    & * {
      box-sizing: border-box;
    }
    & .type-item {
      width: 11.5%;
      margin: 0.5%;
      padding: 0.5%;
      cursor: pointer;
      border-radius: 5px;
      transition: 0.5s;
      position: relative;
      cursor: pointer;

      &:hover {
        border-radius: 2px;

        & img {
          transform: scale(0.8);
        }
      }

      &.active {
        transform: scale(0.7);
      }
      & label {
        position: absolute;
        width: 100%;
        height: 100%;
        background-color: transparent;
        left: 0;
        top: 0;
        z-index: 5;
        cursor: pointer;
      }
      & span {
        color: white;
      }
      & img {
        width: 100%;
        height: 100%;
        transition: 0.5s;
        transform: scale(1);

        &:hover {
          transform: scale(0.8);
        }
      }
    }
  }
}
</style>