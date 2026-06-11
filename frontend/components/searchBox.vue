<template>
  <div
    class="search-modal-container"
    :class="{ open: getShowBox, close: !getShowBox }"
  >
    <div class="modal-container-content">
      <span class="closeButton" @click="closeSearchBox">&#9746;</span>
      <div class="header"><h1>Search</h1></div>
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
            :for="type.name_eng + 'filter-radio'"
            @click="setActiveClass($event, type.name_eng)"
            :ref="type.name_eng"
            :value="type.name_eng"
          >
          </label>
          <input
            type="checkbox"
            hidden
            :id="type.name_eng + 'filter-radio'"
            :value="type.name_eng"
            v-model="typeSelected"
          />
          <img :src="'https://dev.iranhistorymap.com/' + type.icon" />
          <!-- <span>{{ type.name_eng }}</span> -->
        </div>
      </div>
      <section class="inputs">
        <div class="search-input input-container">
          <input
            type="text"
            class="form-control"
            placeholder="Search"
            v-model="search"
            @keypress.enter="setSearchValue"
          />
          <div class="btn-group">
            <button class="pointer button" @click="setSearchValue">
              Search
            </button>
          </div>
        </div>
      </section>
      <div class="result-list-container c-events">
        <!-- <h1 v-if="continuousEvents.length > 0">Continuous Events</h1> -->
        <div
          v-for="(event, index) in getFiltredContinuousEvents"
          :key="'search-item-' + event.id + index"
          class="search-item"
          :class="['type-' + event.type.name_eng]"
          @click="findEvent(event.start_date_year, event.id, event)"
        >
          <div class="content">
            <div class="icon"></div>
            <div class="content_eng">{{ event.title_eng }}</div>
            <!-- <div class="content_eng" v-html="event.content_eng"></div> -->
            <div class="date">{{ event.start_date_year }}</div>
          </div>
        </div>
        <!-- <h1 v-if="nonContinuousEvents.length > 0">Non Continuous Events</h1> -->
        <div
          v-for="(event, index) in getFiltredNonContinuousEvents"
          :key="'search-item-' + event.id + index"
          class="search-item"
          :class="['type-' + event.type.name_eng]"
          @click="findEvent(event.start_date_year, event.id, event)"
        >
          <div class="content">
            <div class="icon"></div>
            <div class="content_eng">{{ event.title_eng }}</div>
            <!-- <div class="content_eng" v-html="event.content_eng"></div> -->
            <div class="date">{{ event.start_date_year }}</div>
          </div>
        </div>
      </div>

      <!-- <button type="button" @click="loginUser">Send</button> -->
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
    continuousEvents: {
      type: Array,
      default: () => [],
    },
    nonContinuousEvents: {
      type: Array,
      default: () => [],
    },
  },
  data() {
    return {
      showPassword: false,
      search: "",
      typeSelected: [],
    };
  },
  computed: {
    getShowBox() {
      return this.$store.getters["getSearchBoxShow"];
    },
    getTypes() {
      return this.$store.getters["getTypesList"];
    },
    getFiltredContinuousEvents() {
      if (this.typeSelected.length > 0) {
        return this.continuousEvents.filter((e) =>
          this.typeSelected.includes(e.type.name_eng)
        );
      } else {
        return this.continuousEvents;
      }
    },
    getFiltredNonContinuousEvents() {
      if (this.typeSelected.length > 0) {
        return this.nonContinuousEvents.filter((e) =>
          this.typeSelected.includes(e.type.name_eng)
        );
      } else {
        return this.nonContinuousEvents;
      }
    },
  },
  methods: {
    triggerShowPassword() {
      this.showPassword = !this.showPassword;
    },
    setSearchValue() {
      this.$emit("input", this.search);
    },
    closeSearchBox() {
      this.$store.commit("SET_SEARCH_BOX_SHOW", false);
    },
    findEventElementById(id) {
      console.count();
      return document.querySelector(`#continus${id}`);
    },
    findEvent(year, id, event) {
      this.closeSearchBox();
      this.$parent.jumpToDate(year);
      this.$nextTick(() => {
        setTimeout(() => {
          let here = document.querySelector(`#events${id}`);
          let resumeWhile = true;

          if (here) {
            here.classList.add("finded-Event");
          }
        }, 500);
      });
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
    search(val) {
      if (val == "") this.$emit("input", val);
    },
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
      & .search-item {
        height: 50px;
        width: 100%;
        margin-bottom: 10px;
        border-radius: 5px;
        overflow: hidden;
        cursor: pointer;

        & .content {
          display: flex;
          align-items: center;
          height: 100%;
          width: 100%;
          padding: 2px 7.5px;
          justify-content: space-between;
          & .icon {
            height: 35px;
            width: 35px;
            display: inline-block;
            width: 43px;
            min-width: 43px;
            height: 43px;
            min-height: 43px;
            background-repeat: no-repeat;
            background-size: contain;
            margin-right: 10px;
          }
          & .title {
            width: 10%;
            white-space: nowrap;
            overflow: hidden;
            text-overflow: ellipsis;
          }
          & .content_eng {
            width: 85%;
            white-space: nowrap;
            overflow: hidden;
            text-overflow: ellipsis;
            text-align: center;
          }
        }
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

  .inputs {
    & input {
      display: flex;
      //   justify-content: center;
      width: 100%;
      height: 100%;
      background-color: transparent;
      border: 0;
      outline: 0;
      color: white;
      padding: 0px 10px;
      font-size: 22px;
    }
    & .input-container {
      display: flex;
      height: 70px;
      background-color: #333;
      margin: 24px auto;
      padding: 0 10px;
      border-radius: 4px;
      margin-bottom: 5px;

      & .btn-group {
        margin: 0 10px;
      }
    }
    & .search-input {
      font-size: 20px;
      & i {
        font-size: 40px;
        position: relative;
        display: flex;
        justify-content: center;
        align-items: center;
        cursor: pointer;
        user-select: none;
      }
    }
  }
  button {
    height: 50px;
    width: 100%;
    border-radius: 6px;
    margin-top: 10px;
    display: flex;
    align-items: center;
    justify-content: center;
    outline: none !important;
    border: none;
    font-size: 17px;
    cursor: pointer;
    position: relative;
    z-index: 10;
    margin-bottom: 87px;
    background-color: #27ae60;
    color: white;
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
      width: 5%;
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