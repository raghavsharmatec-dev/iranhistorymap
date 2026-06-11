<template>
  <div id="_default">
    <header>
      <nuxt-link :to="{ name: 'index' }">
        <img id="logo" src="@/assets/img/logo.svg" alt="logo" />
      </nuxt-link>
      <nav>
        <div @click="setShowModal(true)" v-if="!token">Login</div>
        <div @click="setSignupShowModal(true)" v-if="!token">Signup</div>
        <div @click="signout" v-if="token">Logout</div>
        <div @click="showAbout = true">About</div>
        <div @click="setShowSearchBox">Search</div>
        <div @click="setShowFilterBox">Filter</div>
        <div class="option theme-btn mrl-3">
          <div @click="changeTheme()" v-if="isDark">
            <img src="~/assets/img/sun.svg" />
          </div>
          <div @click="changeTheme()" v-else>
            <img src="~/assets/img/moon.svg" />
          </div>
        </div>
      </nav>
    </header>

    <Nuxt />
    <vue-snotify></vue-snotify>
    <!-- loading   -->
    <transition-group name="fade">
      <div key="1" class="overlay" v-show="loading"></div>
      <div key="2" class="loading" v-show="loading">
        <svg
          version="1.1"
          baseProfile="basic"
          id="Layer_1"
          xmlns="http://www.w3.org/2000/svg"
          xmlns:xlink="http://www.w3.org/1999/xlink"
          x="0px"
          y="0px"
          viewBox="0 0 281.1 285.1"
          xml:space="preserve"
          width="281.1000061035156"
          height="285.1000061035156"
        >
          <style type="text/css">
            .st0 {
              fill: #da0e15;
              stroke: #ffffff;
              stroke-width: 4;
              stroke-miterlimit: 10;
            }
            .st1 {
              fill: #209f3f;
              stroke: #ffffff;
              stroke-width: 4;
              stroke-miterlimit: 10;
            }
            .st2 {
              fill: #ffffff;
            }
          </style>
          <g>
            <path
              class="st0 svg-elem-1"
              d="M68.4,141.1c0,13.2-10.7,24-24,24c-13.2,0-24-10.7-24-24c0-13.2,10.7-24,24-24
		C57.7,117.1,68.4,127.8,68.4,141.1z"
            ></path>
            <path
              class="st0 svg-elem-1"
              d="M144.9,69.5c-13.2,1.2-24.8-8.5-26-21.7c-1.2-13.2,8.5-24.8,21.7-26c13.2-1.2,24.8,8.5,26,21.7
		C167.8,56.7,158.1,68.4,144.9,69.5z"
            ></path>
            <path
              class="st0 svg-elem-1"
              d="M149.4,263.3c-13.2,1.2-24.8-8.5-26-21.7c-1.2-13.2,8.5-24.8,21.7-26c13.2-1.2,24.9,8.5,26,21.7
		C172.4,250.5,162.6,262.2,149.4,263.3z"
            ></path>
            <path
              class="st0 svg-elem-1"
              d="M260.8,141.1c0,13.2-10.7,24-24,24c-13.2,0-24-10.7-24-24c0-13.2,10.7-24,24-24
		C250.1,117.1,260.8,127.8,260.8,141.1z"
            ></path>
            <path
              class="st1 svg-elem-5"
              d="M133.3,134.1c0,0-8.2-3.3-20-8.9C89,113.7,49,86.7,32.7,65.6c-24.2-31.3-5-39.3-5-39.3s14.9-7.6,40.9,12
		c26.5,19.6,46.4,52.2,56.7,75.9C130.5,126,133.3,134.1,133.3,134.1z"
            ></path>
            <path
              class="st1 svg-elem-5"
              d="M135.4,152.6c0,0-3.4,7.6-9,18.8c-12.1,23.9-34.6,58-56.4,73.9c-32,23.3-45.5,9.6-45.5,9.6s-13.1-9.2,7.2-34.7
		c20-25.4,58.1-49.9,82.2-59.7C126.6,155.3,135.4,152.6,135.4,152.6z"
            ></path>
            <path
              class="st1 svg-elem-5"
              d="M253.2,258.8c0,0-14.8,7.6-40.9-11.9c-26.7-19.6-46.8-52.5-57.1-76.1c-5.1-11.7-7.9-19.6-7.9-19.6
		s8.1,3.3,19.8,8.8c24.4,11.4,64.5,38.4,81,59.4C272.4,250.7,253.2,258.8,253.2,258.8z"
            ></path>
            <path
              class="st1 svg-elem-5"
              d="M249.9,62.2c-20.1,26.5-59.6,52-83.3,61.9c-11.6,4.8-19.4,7.4-19.4,7.4s3-7,8-17.4
		C166.7,90.2,189,54.3,211,37.7c31.6-23.8,45.4-10.4,45.4-10.4S269.8,36.4,249.9,62.2z"
            ></path>
            <path
              class="st2 svg-elem-9"
              d="M172.4,142.5c0,6.5-1.9,12.5-5.3,17.6c-3,4.5-7.1,8.3-12,10.8c-4.4,2.3-9.5,3.6-14.8,3.6c-5,0-9.7-1.1-14-3.2
		c-5.1-2.5-9.4-6.2-12.6-10.9c-3.5-5.1-5.5-11.3-5.5-18c0-6.4,1.9-12.3,5-17.3c3-4.6,7.1-8.5,12-11.1c4.5-2.4,9.6-3.7,15-3.7
		c5.3,0,10.4,1.3,14.8,3.6c4.6,2.4,8.5,5.8,11.4,10C170.2,129.3,172.4,135.6,172.4,142.5z"
            ></path>
          </g>
        </svg>
        <div class="message">
          Receiving information... <br />
          Please be patient! <br />
          {{ loadingText }}
        </div>
      </div>
    </transition-group>

    <!--  about popup  -->
    <transition-group name="fade">
      <div
        key="1"
        class="overlay"
        style="cursor: pointer"
        v-show="showAbout"
        @click="showAbout = false"
      ></div>
      <div key="2" v-show="showAbout" class="about">
        <img
          class="close"
          src="@/assets/img/close.svg"
          alt="close"
          @click="showAbout = false"
        />
        <div
          v-html="getAboutPageInformation"
          :class="{ whiteColor: isDark }"
        ></div>
        <!-- <h3>Iran History Map</h3>

        <p class="p1">
          Whether they take the form of crude markings in the sand or of the
          most sophisticated computer graphics, maps have in common, as do the
          works of historians, a packaging of vicarious experience.
        </p>
        <p class="p2">
          John Lewis Gaddis, The Landscape of History: How Historians Map the
          Past
        </p>
        <p class="p3">
          Welcome to the Iran History Map website, where you can view Iran's
          3000-year history through a graphical interface.
        </p>
        <h4>Why a map?</h4>
        <p>
          The Iranian civilization is one of the oldest in the world. It has a
          history full of notable events, including wars, revolutions,
          invasions, occupations, downfalls, and rivalries, as well as
          religious, political, social, and intellectual movements.
          Additionally, scores of scholars in literature, poetry, art,
          philosophy, religion, medicine, astronomy, and other disciplines have
          contributed to Iran's cultural and social heritage, which now
          constitutes, for the most part, the shared identity of Iranians.
        </p>
        <p>
          Countless historians have presented comprehensive accounts of these
          events and contributions. However, the narrative form traditionally
          utilized by these accounts can only describe a single stream of
          events, for instance, the events associated with the administration of
          a single dynasty. The traditional narrative would work as long as the
          dynasties follow one another in sequence, but in reality, this is
          rare. In most periods, especially between the 9th and 14th centuries
          CE, different dynasties ruled different parts of Iran concurrently. A
          single stream of narration does not capture the simultaneity of events
          associated with various dynasties in such cases. Likewise, the
          realization of the significant events occurring concurrently in the
          rest of the world is also overlooked. The dynamics of local history
          cannot be understood without such a broad perspective.
        </p>
        <p>
          This page uses a graphic template to display a visual overview, a
          chronological landscape, and a map of Iran's history to make it easier
          to comprehend. Using this approach encourages the reader to consider
          the relationships between historical events. In addition, it provides
          a panoramic view of Iranian history within the background of
          significant events occurring elsewhere, particularly in the region.
        </p>
        <p>
          This page uses a graphic template to depict a visual overview, a
          chronological landscape, and a map of Iran's history to make it more
          comprehensible. This approach should encourage the reader to think
          about the interrelations between historical occasions. Furthermore,
          the page represents a panoramic view of Iran's history in the context
          of the significant relative events occurring elsewhere, especially in
          the region.
        </p>
        <h4>Reading the map</h4>
        <p>
          Click on the appropriate button right above the timeline to view the
          map on century, decade, or year scales. You can apply all three scales
          throughout the map from 1000 BC to the present. However, it is more
          convenient to use the century-scale for pre-Islamic history, the
          decade-scale for the 7th to 19th centuries, and the year-scale for the
          modern period.
        </p>
        <p>
          The first horizontal bar below the timeline gives an overview of the
          period. Under the first bar, there is a second bar assigned to serve
          the matter of clerics (this only applies to the last five centuries,
          when clerics began to gain power in the country). The remaining bars
          contain very brief descriptions of various ruling dynasties or the
          administration of their viziers (to read the contents of the bars, you
          need to move your mouse over them). Figures corresponding to the left
          and right ends of the bar indicate the beginning and end of its
          period.
        </p>
        <p>
          At the bottom of the map, short-term events, such as war, death,
          publication of a book, or something similar, are depicted by icons
          described in the following table. The figure directly above the icon
          on the timeline shows the date of the event. Here again, to see the
          description of the icons, you need to move your mouse over them.
        </p>
        <table>
          <thead>
            <tr>
              <th>Event Description</th>
              <th>Event Symbol</th>
            </tr>
          </thead>
          <tbody>
            <tr
              v-for="(item, index) in types.items"
              :key="index + 'in default'"
            >
              <td>{{ item.description_eng }}</td>
              <td>
                <div
                  class="icon"
                  :style="{ backgroundColor: item.background_color }"
                >
                  <img
                    :src="'http://dev.iranhistorymap.com/' + item.icon"
                    alt="event icon"
                    v-if="item.icon"
                  />
                </div>
              </td>
            </tr>
          </tbody>
        </table> -->
        <!-- <h4>Reading the map</h4>
        <p>
          Reading, as an example, the 1870-75 time window, we can immediately
          see that:
        </p>
        <ul>
          <li>Hard famine hits the country in mid-1871.</li>
          <li>
            Popular Science magazine first publishes in the US in the spring of
            the year 1872.
          </li>
          <li>The telephone appears in the spring of 1876.</li>
          <li>
            Naser al-Din Shah appoints Mirza Hosein Khan Moshir al-Dowla as
            vizier at the end of 1871, and the latter serves in that post for
            over two years (the yellow bar).
          </li>
          <li>
            After the British envoy to Iran, Charles Alison, dies in mid-1872 in
            Tehran, William Taylour Thomson replaces him (the lowermost bar).
          </li>
          <li>
            In April 1873, Naser al-Din Shah spends about six months in Europe
            (the narrow orange bar in the middle of the map).
          </li>
        </ul>
        <p>
          The topmost bar immediately below the timeline gives an overall view
          of the country's general atmosphere during each period.
        </p> -->
      </div>
    </transition-group>
    <Login :showModal="showLoginModal" @showLoginModal="setShowModal(false)" />
    <Signup
      :showModal="showSignupModal"
      @showLoginModal="setSignupShowModal(false)"
    />
  </div>
</template>

<script>
export default {
  data() {
    return {
      loading: true,
      loadingText: "0%",
      showAbout: false,
      types: {
        items: [],
        created: "",
      },
      showLoginModal: false,
      showSignupModal: false,
    };
  },

  methods: {
    setShowSearchBox() {
      this.$store.commit("SET_SEARCH_BOX_SHOW", true);
    },
    setShowFilterBox() {
      this.$store.commit("SET_FILTER_BOX_SHOW", true);
    },
    setShowModal(val) {
      this.showLoginModal = val;
    },
    setSignupShowModal(val) {
      this.showSignupModal = val;
    },
    signout() {
      this.$store.dispatch("signout");
    },

    getTypes: async function () {
      try {
        const { data } = await this.$axios.get("/v1/etypes?sort=name_eng");
        this.types.items = data.etypes;
        this.$store.commit("SET_TYPES_LIST", data.etypes);
        this.created = new Date();
        localStorage.types = JSON.stringify(this.types);
      } catch (e) {
        this.$snotify.error("error");
        this.$snotify.error(e.response.data.error);
      }
    },
    autoLogin() {
      console.log("auto-login");
      this.$store.dispatch("autoLogin");
    },
  },
  computed: {
    token() {
      return this.$store.getters["getToken"];
    },
    getAboutPageInformation() {
      return this.$store.getters["getAboutPageInformation"];
    },
  },
  mounted() {
    this.getTypes();
    console.log(
      "%c7/11/2022",
      "font-weight: bold; font-size: 60px;color: #d5a973; background:#333333;padding:10px;margin:25px 0;"
    );
    this.autoLogin();
  },

  watch: {
    "$store.state.loading": function () {
      this.loading = this.$store.state.loading;
    },
    "$store.state.loadingText": function () {
      this.loadingText = this.$store.state.loadingText;
    },
  },
};
</script>
<style lang="scss">
html {
  font-family: "Source Sans Pro", -apple-system, BlinkMacSystemFont, "Segoe UI",
    Roboto, "Helvetica Neue", Arial, sans-serif;
  font-size: 16px;
  word-spacing: 1px;
  -ms-text-size-adjust: 100%;
  -webkit-text-size-adjust: 100%;
  -moz-osx-font-smoothing: grayscale;
  -webkit-font-smoothing: antialiased;
  box-sizing: border-box;
}

.dark-theme {
  --back: #1f2024;
  --text: white;
}
.light-theme {
  --back: #bababa;
  --text: #1f2024;
}

*,
*::before,
*::after {
  box-sizing: border-box;
  margin: 0;
}

html,
body,
#__nuxt,
#__layout,
#_default {
  height: 100%;
  min-height: 100%;
}

body {
  background: var(--back);
  color: var(--text);
}

header {
  display: flex;
  width: 100%;
  justify-content: space-between;
  align-items: flex-start;
  height: 100px;
  padding: 24px 35px;

  #logo {
    height: 60px;
  }

  nav {
    display: flex;
    z-index: 10;
    justify-content: center;
    align-items: center;

    div {
      margin-left: 15px;
      cursor: pointer;
    }

    a {
      text-decoration: none;
      color: var(--text);
      cursor: pointer;
    }
  }
}

.overlay {
  background: rgba(0, 0, 0, 0.6);
  position: fixed;
  top: 0;
  left: 0;
  z-index: 100;
  width: 100%;
  height: 100%;
}

.loading {
  position: fixed;
  top: 0;
  left: 0;
  z-index: 100;
  width: 100%;
  height: 100%;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;

  svg {
    max-width: 50%;
    max-height: 50%;
  }

  .message {
    text-align: center;
    font-size: 20px;
    margin-top: 15px;
  }

  .inner {
    transform-origin: center;
    animation: "loading" 4s infinite;
  }

  & svg .svg-elem-1 {
    stroke-dashoffset: 152.8312225341797px;
    stroke-dasharray: 152.8312225341797px;
    // animation-name: svg1;
    animation-direction: alternate;
    animation-duration: 7s;
    animation-timing-function: cubic-bezier(0.68, -0.55, 0.265, 1.55);
    animation-iteration-count: infinite;
    animation-fill-mode: both;
  }

  @keyframes svg1 {
    0% {
      fill: rgb(218, 14, 21);
      stroke-dashoffset: 0;
      // stroke-dasharray: 0;
    }
    100% {
      stroke-dashoffset: 152.8312225341797px;
      // stroke-dasharray: 152.8312225341797px;
      fill: transparent;
    }
  }
  & svg.active .svg-elem-1 {
    stroke-dashoffset: 0;
    fill: rgb(218, 14, 21);
  }
  & svg .svg-elem-5 {
    stroke-dashoffset: 331.4892272949219px;
    stroke-dasharray: 331.4892272949219px;

    // animation-name: svg5;
    animation-direction: alternate;
    animation-duration: 7s;
    animation-timing-function: cubic-bezier(0.68, -0.55, 0.265, 1.55);
    animation-iteration-count: infinite;
    animation-fill-mode: both;
  }
  @keyframes svg5 {
    0% {
      stroke-dashoffset: 0;
      fill: rgb(32, 159, 63);
      // stroke-dasharray: 0;
    }
    100% {
      stroke-dashoffset: 330.4892272949219px;
      // stroke-dasharray: 152.8312225341797px;
      fill: transparent;
    }
  }
  & svg.active .svg-elem-5 {
    stroke-dashoffset: 0;
    fill: rgb(32, 159, 63);
  }

  // & svg .svg-elem-6 {
  //   stroke-dashoffset: 330.4187316894531px;
  //   stroke-dasharray: 330.4187316894531px;
  //   fill: transparent;
  //   -webkit-transition: stroke-dashoffset 1s cubic-bezier(0.47, 0, 0.745, 0.715)
  //       7.5s,
  //     fill 0.7s cubic-bezier(0.68, -0.55, 0.265, 1.55) 1.3s;
  //   transition: stroke-dashoffset 1s cubic-bezier(0.47, 0, 0.745, 0.715) 7.5s,
  //     fill 0.7s cubic-bezier(0.68, -0.55, 0.265, 1.55) 1.3s;
  // }

  & svg.active .svg-elem-6 {
    stroke-dashoffset: 0;
    fill: rgb(32, 159, 63);
  }

  // & svg .svg-elem-7 {
  //   stroke-dashoffset: 331.6190185546875px;
  //   stroke-dasharray: 331.6190185546875px;
  //   fill: transparent;
  //   -webkit-transition: stroke-dashoffset 1s cubic-bezier(0.47, 0, 0.745, 0.715)
  //       9s,
  //     fill 0.7s cubic-bezier(0.68, -0.55, 0.265, 1.55) 1.4000000000000001s;
  //   transition: stroke-dashoffset 1s cubic-bezier(0.47, 0, 0.745, 0.715) 9s,
  //     fill 0.7s cubic-bezier(0.68, -0.55, 0.265, 1.55) 1.4000000000000001s;
  // }

  & svg.active .svg-elem-7 {
    stroke-dashoffset: 0;
    fill: rgb(32, 159, 63);
  }

  // & svg .svg-elem-8 {
  //   stroke-dashoffset: 330.6286315917969px;
  //   stroke-dasharray: 330.6286315917969px;
  //   fill: transparent;
  //   -webkit-transition: stroke-dashoffset 1s cubic-bezier(0.47, 0, 0.745, 0.715)
  //       10.5s,
  //     fill 0.7s cubic-bezier(0.68, -0.55, 0.265, 1.55) 1.5s;
  //   transition: stroke-dashoffset 1s cubic-bezier(0.47, 0, 0.745, 0.715) 10.5s,
  //     fill 0.7s cubic-bezier(0.68, -0.55, 0.265, 1.55) 1.5s;
  // }

  & svg.active .svg-elem-8 {
    stroke-dashoffset: 0;
    fill: rgb(32, 159, 63);
  }

  & svg .svg-elem-9 {
    //   stroke-dashoffset: 203.72201538085938px;
    //   stroke-dasharray: 203.72201538085938px;
    //   fill: transparent;
    //   -webkit-transition: stroke-dashoffset 1s cubic-bezier(0.47, 0, 0.745, 0.715)
    //       12s,
    //     fill 0.7s cubic-bezier(0.68, -0.55, 0.265, 1.55) 1.6s;
    //   transition: stroke-dashoffset 1s cubic-bezier(0.47, 0, 0.745, 0.715) 12s,
    //     fill 0.7s cubic-bezier(0.68, -0.55, 0.265, 1.55) 1.6s;
    // animation-name: svg9;
    animation-direction: alternate;
    animation-duration: 7s;
    animation-timing-function: cubic-bezier(0.68, -0.55, 0.265, 1.55);
    animation-iteration-count: infinite;
    animation-fill-mode: both;
  }
  @keyframes svg9 {
    0% {
      stroke-dashoffset: 0;
      fill: rgb(255, 255, 255); // stroke-dasharray: 0;
    }
    100% {
      stroke-dashoffset: 203.72201538085938px;
      // stroke-dasharray: 152.8312225341797px;
      fill: transparent;
    }
  }
  & svg.active .svg-elem-5 {
    stroke-dashoffset: 0;
    fill: rgb(32, 159, 63);
  }

  & svg.active .svg-elem-9 {
    stroke-dashoffset: 0;
    fill: rgb(255, 255, 255);
  }
}

@keyframes loading {
  0% {
    transform: scale(1);
  }
  20% {
    transform: scale(0.5) rotate(90deg);
  }
  40% {
    transform: scale(1) rotate(180deg);
  }
  60% {
    transform: scale(1) rotate(180deg);
  }
  80% {
    transform: scale(0.5) rotate(270deg);
  }
  100% {
    transform: scale(1) rotate(360deg);
  }
}

.fade-enter-active,
.fade-leave-active {
  transition: opacity 0.3s;
}

.fade-enter, .fade-leave-to /* .fade-leave-active below version 2.1.8 */ {
  opacity: 0;
}

.about {
  color: white;
  &::-webkit-scrollbar {
    width: 12px;
    /* outline: solid cyan; */
    /* box-shadow: 8px 0 4px grey; */
    z-index: 8888888888;
    border: 3.5px solid #1f2024;
    border-radius: 6px;
    background: #353639;
  }
  /* Track */
  &::-webkit-scrollbar-track {
    // box-shadow: inset 0 0 5px grey;
    border-radius: 2px;
  }
  /* Handle */
  &::-webkit-scrollbar-thumb {
    background: #9e9e9e;
    border-radius: 2px;
  }
  /* Handle on hover */
  &::-webkit-scrollbar-thumb:hover {
    background: #747474;
  }
  z-index: 102;
  position: fixed;
  top: 50%;
  left: 50%;
  background: #1f2024;
  transform: translate(-50%, -50%);
  width: 80%;
  max-height: 90%;
  border-radius: 5px;
  display: flex;
  flex-direction: column;
  justify-content: start;
  padding: 10px 25px 50px 25px;
  overflow: auto;

  .close {
    width: 25px;
    display: block;
    margin-right: 0;
    margin-left: auto;
    cursor: pointer;
    margin-bottom: 10px;
  }
  p {
    text-align: justify;
    margin-bottom: 10px;
  }
  .p1 {
    margin-bottom: 25px;
  }
  .p2 {
    margin-bottom: 50px;
  }
  .p3 {
    margin-bottom: 15px;
  }
  h3 {
    text-align: center;
    margin-bottom: 15px;
  }
  h4 {
    margin-bottom: 5px;
  }

  table {
    border: 1px solid white;
    margin: 15px 0;

    .icon {
      width: 50px;
      border-radius: 5px;
      margin: auto;

      img {
        width: 100%;
      }
    }
  }
  td,
  th {
    border-bottom: 1px solid white;
    padding: 10px;
  }
  tr td:nth-of-type(2),
  tr th:nth-of-type(2) {
    border-left: 1px solid white;
  }
  ul {
    margin-bottom: 15px;
  }
}

@media (max-width: 575.98px) {
}

// Small devices (landscape phones, less than 768px)
@media (max-width: 767.98px) {
  html {
    font-size: 10px;
  }
  header {
    width: 100%;
    height: 75px;
    padding: 5px 15px;
    flex-direction: column;

    #logo {
      height: 50px;
    }

    nav {
      display: flex;

      div {
        margin-left: 5px;
      }
    }
  }

  .loading {
    .message {
      font-size: 14px;
    }
  }

  .about {
    width: 90%;
    max-height: 90%;
    padding: 10px 15px 50px 15px;

    .close {
      width: 20px;
    }
  }
}

// Medium devices (tablets, less than 992px)
@media (max-width: 991.98px) {
}

// Large devices (desktops, less than 1200px)
@media (max-width: 1199.98px) {
}

.debug {
  width: 100%;
  min-height: 100px;
  background: white;
  color: black;
  border: 2px solid red;
  position: fixed;
  right: 0;
  top: 0;
  z-index: 10;
}

.debug1 {
  background: rgba(145, 167, 20, 0.8);
}

.debug2 {
  background: rgba(145, 14, 20, 0.8);
}

.debug3 {
  background: rgba(14, 167, 20, 0.8);
}
</style>
