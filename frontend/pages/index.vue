<template>
  <main>
    <div class="year-num">
      <!-- {{
        showEvents.startYear >= 0
          ? Math.abs(showEvents.startYear) + " AC"
          : Math.abs(showEvents.startYear) + " BC"
      }}
      ~
      {{
        showEvents.endYear >= 0
          ? Math.abs(showEvents.endYear) + " AC"
          : Math.abs(showEvents.endYear) + " BC"
      }} -->
      <!-- <span class="zoom-text"
        >({{ settings.grid.yearsCount }} year<span
          v-show="settings.grid.yearsCount !== 1"
          >s</span
        >
        in screen)</span
      > -->
      <div class="tools">
        <div class="btn-group">
          <button @click.self="changeByText(2)" class="pointer button">
            Century
          </button>
          <button @click.self="changeByText(1)" class="pointer button">
            Decade
          </button>
          <button @click.self="changeByText(0)" class="pointer button">
            Year
          </button>
        </div>
        <div class="go-to-container btn-group mr-0">
          <label for="goto">Go to year</label>
          <input
            id="goto"
            class="button"
            v-model="jump.date"
            @keyup.enter="jumpToDate(jump.date)"
            type="number"
            :min="settings.date.start"
            :max="settings.date.end"
          />
        </div>
        <button class="button-jump" @click="jumpToDate(jump.date)">Jump</button>
      </div>
    </div>
    <div
      id="board"
      @scroll="scrollBoard"
      ref="board"
      :class="'zoom' + zoom.level"
    >
      <div
        class="container"
        :style="{ minWidth: yearsCount * gridYearWidth + 'px' }"
      >
        <section class="yearsNumber">
          <div
            class="year-box"
            v-for="(yearItem, index) in gls.items"
            :style="{
              transform: 'translateX(' + yearItem.transform + 'px)',
              width: yearItem.width + 'px',
            }"
            :key="index + 'ss'"
          >
            <div class="number" :class="{ transform: zoom.level == 2 }">
              <span v-if="zoom.level != 2">
                {{
                  yearItem.year >= 0
                    ? zoom.level == 0
                      ? yearItem.year + " AC"
                      : yearItem.year + 1 + " AC"
                    : Math.abs(yearItem.year) + " BC"
                }}
              </span>
              <span v-else>
                {{ yearItem.year }}
              </span>
            </div>
            <div class="number-lines" v-if="zoom.level == 0">
              <div
                class="month-box"
                v-for="(monthItem, index) in settings.grid.monthsCount"
                :key="index + 'xxx'"
              >
                <span v-if="index + 1 != 0">{{ index + 1 }}</span>
              </div>
            </div>
          </div>
        </section>

        <section class="guideline">
          <!-- <div
            class="guid-color-container"
            style="::-webkit-scrollbar-thumb: green"
          >
            <div
              v-for="(item, key) in currentEventColors"
              class="item"
              :key="currentEventColors[key].color || Math.random() + 'colors'"
              v-show="Object.keys(currentEventColors).length > 0"
            >
              <span>{{ key }}</span>
              <span
                class="color"
                :style="{
                  background:
                    eventColors[key] && eventColors[key].color
                      ? eventColors[key].color
                      : '?',
                }"
              ></span>
            </div>
          </div> -->

          <div
            class="year-box"
            v-for="(yearItem, index) in gls.items"
            :style="{
              transform: 'translateX(' + yearItem.transform + 'px)',
              width: yearItem.width + 'px',
            }"
            :key="index + 'aa'"
          >
            <div class="lines">
              <div
                class="month-box"
                v-for="(monthItem, index) in settings.grid.monthsCount"
                :key="index + 'xxx'"
              >
                <span>{{ index + 1 }}</span>
              </div>
            </div>
          </div>
        </section>

        <section class="events" id="xxx">
          <div
            class="c-events"
            ref="c-events-container"
            :style="{
              minHeight: minHeighter + 'px',
            }"
          >
            <div class="flex-box">
              <div
                class="item ce-item"
                v-for="(event, index) in showFilteredEevents.continues"
                :id="'events' + event.details.id"
                :key="index + 'gg'"
                :style="{
                  transform: calcTranslateX(event),
                  width: calcWidth(event),
                  height: showEvents.continuousEventHeight + 'px',
                  background: event['highlight'],
                }"
                :class="'type-' + event.details.type.name_eng"
                @click="openEventClick(event)"
              >
                <!-- {{ callingCounter() }} -->
                <div class="content" id="ev">
                  <tippy
                    :arrow="true"
                    boundary="viewport"
                    animation="shift-toward"
                    :touchHold="true"
                    :followCursor="true"
                    :delay="[1000, 0]"
                    :key="index + 'tooltip'"
                    :maxWidth="windowWidth"
                  >
                    <!-- <div v-html="event.details.content_eng">
                      <div c
                      </div -->
                    <div class="toolTip">
                      <div class="type-date">
                        <h2>
                          <span
                            class="icon"
                            :class="[event.details.type.name_eng]"
                          ></span>
                          {{ event.details.type.name_eng }}
                        </h2>
                        <span v-if="event.startDateYear != event.endDateYear"
                          >{{ event.startDateYear }}/{{
                            event.startDateMonth
                          }}
                          ~ {{ event.endDateYear }}/{{
                            event.endDateMonth
                          }}</span
                        >
                        <span v-else
                          >{{ event.startDateYear }}/{{
                            event.startDateMonth
                          }}</span
                        >
                      </div>
                      <h1
                        v-if="
                          event.details.type.name_eng != 'Overview' &&
                          event.details.type.name_eng != 'Clergy'
                        "
                      >
                        {{ event.details.title_eng }}
                      </h1>
                      <div
                        class="detail"
                        v-html="event.details.content_eng"
                      ></div>
                    </div>
                  </tippy>
                  <span class="icon"></span>
                  <div class="title" v-html="event.details.title_eng"></div>
                </div>
              </div>
            </div>
          </div>

          <div class="nc-events" v-if="zoom.level != 2">
            <div
              class="grid"
              :style="{
                transform: 'translateX(' + showEvents.translateNCE + 'px)',
                width:
                  (this.settings.grid.yearsCount + 2) * gridYearWidth + 'px',
                gridAutoColumns: gridMonthWidth - 4 + 'px',
              }"
              :class="{ 'borderRadius_zoom-2': zoom.level == 2 }"
            >
              <div
                class="item"
                v-for="(event, index) in filterNonContinuesEvent"
                :id="'events' + event.details.id"
                :style="{
                  gridColumnStart: event.gridStart,
                  gridColumnEnd: event.gridEnd,
                  minHeight: gridMonthWidth + 'px',
                  minWidth: gridMonthWidth + 'px',
                  'background-color': event.highlight,
                  transform: calcTranslateXNCV(event),
                }"
                :class="['type-' + event.details.type.name_eng, ,]"
                @click="openEventClick(event)"
                :key="index + 'felkfo'"
              >
                <tippy
                  :arrow="true"
                  boundary="viewport"
                  animation="shift-toward"
                  :touchHold="true"
                  :followCursor="true"
                  :delay="[1000, 0]"
                  :key="index + 'tooltip'"
                  :maxWidth="windowWidth"
                >
                  <!-- <div v-html="event.details.content_eng">
                      <div c
                      </div -->
                  <div class="toolTip">
                    <div class="type-date">
                      <h2>
                        <span
                          class="icon"
                          :class="[event.details.type.name_eng]"
                        ></span>
                        {{ event.details.type.name_eng }}
                      </h2>
                      <span v-if="event.startDateYear != event.endDateYear"
                        >{{ event.startDateYear }}/{{ event.startDateMonth }} ~
                        {{ event.endDateYear }}/{{ event.endDateMonth }}</span
                      >
                      <span v-else
                        >{{ event.startDateYear }}/{{
                          event.startDateMonth
                        }}</span
                      >
                    </div>
                    <h1>{{ event.details.title_eng }}</h1>
                    <div
                      class="detail"
                      v-html="event.details.content_eng"
                    ></div>
                  </div>
                </tippy>
                <div class="content" v-if="zoom.level === 0">
                  <div class="topbar">
                    <div class="type-logo"></div>
                    <span>
                      {{ event.startDateYear }}/{{ event.startDateMonth }}
                    </span>
                  </div>
                  <p>
                    {{ event.details.title_eng }}
                  </p>
                </div>
              </div>
            </div>
          </div>
        </section>
      </div>
    </div>
    <div class="cache" @click="reloadPage">
      <img src="@/assets/img/refresh.svg" alt="refresh" />
      Last update: {{ cache.lastTime.getFullYear() }}/{{
        cache.lastTime.getMonth() + 1
      }}/{{ cache.lastTime.getDate() }} {{ cache.lastTime.getHours() }}:{{
        cache.lastTime.getMinutes()
      }}:{{ cache.lastTime.getSeconds() }}
    </div>

    <!--  event popup  -->
    <transition-group name="fade">
      <div
        key="1"
        class="overlay ovx"
        v-show="openEvent.show"
        @click="openEvent.show = false"
      ></div>
      <div
        :key="openEvent.event.details.content_eng"
        v-show="openEvent.show"
        class="open-event ovx"
      >
        <img
          class="close"
          src="@/assets/img/close.svg"
          alt="close"
          @click="openEvent.show = false"
        />
        <div class="type-date ovx">
          <h2 class="ovx">
            <span
              class="icon ovx"
              :class="[openEvent.event.details.type.name_eng]"
            ></span>
            {{ openEvent.event.details.type.name_eng }}
          </h2>
          <span
            class="ovx"
            v-if="openEvent.event.startDateYear != openEvent.event.endDateYear"
            >{{ openEvent.event.startDateYear }}/{{
              openEvent.event.startDateMonth
            }}
            ~ {{ openEvent.event.endDateYear }}/{{
              openEvent.event.endDateMonth
            }}</span
          >
          <span class="ovx" v-else
            >{{ openEvent.event.startDateYear }}/{{
              openEvent.event.startDateMonth
            }}</span
          >
        </div>
        <h1
          class="ovx"
          v-if="
            openEvent.event.details.type.name_eng != 'Overview' &&
            openEvent.event.details.type.name_eng != 'Clergy'
          "
        >
          {{ openEvent.event.details.title_eng }}
        </h1>
        <div
          class="detail ovx"
          v-html="openEvent.event.details.content_eng"
        ></div>
        <hr />
        <div
          class="ref ovx"
          v-show="
            openEvent.event.details.wikipedia || openEvent.event.details.iranica
          "
        >
          References: <br />
          <a class="ovx" :href="openEvent.event.details.wikipedia">{{
            openEvent.event.details.wikipedia
          }}</a>
          <a class="ovx" :href="openEvent.event.details.iranica">{{
            openEvent.event.details.iranica
          }}</a>
        </div>
        <div class="tags ovx" v-show="openEvent.event.details.tags.length">
          Tags: <br /><br />
          <span
            class="ovx"
            v-for="(tag, index) in openEvent.event.details.tags"
            :key="'tags' + index"
          >
            {{ tag.name_eng }}
          </span>
        </div>
        <hr />
        <CommentBox
          v-if="openEvent.show"
          :eventId="openEvent.event.details.id"
          :title="openEvent.event.details.title_eng"
        />
      </div>
    </transition-group>

    <!--  jump to popup   -->
    <transition-group name="fade">
      <div
        key="1"
        class="overlay"
        v-show="jump.show"
        @click="jump.show = false"
      ></div>
      <div key="2" v-show="jump.show" class="jump-to">
        <p>Enter a year that you want jump!</p>
        <input
          v-model="jump.date"
          @keyup.enter="jumpToDate(jump.date)"
          type="number"
          :min="settings.date.start"
          :max="settings.date.end"
        />
        <button @click="jumpToDate(jump.date)">Jump</button>
      </div>
    </transition-group>

    <SearchBox
      keep-alive
      v-model="searchBoxValue"
      :resultSearch="resultSearch"
      :continuousEvents="continuesEventListSearchResult"
      :nonContinuousEvents="nonContinuesEventListSearchResult"
    />
    <FilterBox keep-alive />

    <!--  make events style  -->
    <style>
      {{  types.styles  }}
    </style>
  </main>
</template>

<script>
export default {
  data() {
    return {
      showFilteredEevents: {
        continues: [],
        nonContinues: [],
      },
      seletedEventsTags: [],
      searchBoxValue: "",
      resultSearch: {},
      continuesEventListSearchResult: [],
      nonContinuesEventListSearchResult: [],
      tooltipTimer: "",
      tooltipEvent: {},
      showToolTip: false,
      styleData: {},
      randomColors: [
        "#cf667f",
        "#b6767d",
        "#ff8291",
        "#d8626e",
        "#ff9e9b",
        "#ffc4c0",
        "#ff827e",
        "#ffdfdb",
        "#ff947c",
        "#d06a4d",
        "#ff8b65",
        "#c77051",
        "#ffc6ac",
        "#ed8650",
        "#a97e67",
        "#ffb489",
        "#ffa168",
        "#c67233",
        "#b77a45",
        "#ffd8b7",
        "#d38b38",
        "#ffbd6b",
        "#fff4e9",
        "#a68150",
        "#e0a546",
        "#ffe7c9",
        "#b78c25",
        "#a38334",
        "#ffda8a",
        "#a3841b",
        "#ffe783",
        "#ffeea9",
        "#938965",
        "#fff898",
        "#a7aa3a",
        "#bec756",
        "#88887e",
        "#838d41",
        "#f4ffac",
        "#f6ffcd",
        "#d1f586",
        "#b1d669",
        "#8eba51",
        "#72914c",
        "#c5ff97",
        "#7b8d6d",
        "#6f915e",
        "#529c41",
        "#b0ffa6",
        "#c1ffbb",
        "#80d87e",
        "#d7ffe1",
        "#8bffb7",
        "#01a462",
        "#3d976e",
        "#61f9bc",
        "#009f71",
        "#01c48f",
        "#01d4a6",
        "#49ffd4",
        "#4b9480",
        "#9cffe3",
        "#1bf4ca",
        "#69ffe3",
        "#00e9e3",
        "#01c7c4",
        "#8cfdff",
        "#00becb",
        "#1695a5",
        "#9ceeff",
        "#01cdec",
        "#dbf7ff",
        "#4b90a7",
        "#60d7ff",
        "#01b9fa",
        "#82cfff",
        "#b3ddff",
        "#2f8fc4",
        "#5d8cb6",
        "#55b6ff",
        "#198ddc",
        "#92beff",
        "#569eff",
        "#e5e8ff",
        "#a8b3ff",
        "#827bdf",
        "#8a80b8",
        "#ddc4ff",
        "#b170ce",
        "#f1b7ff",
        "#fcceff",
        "#b170b4",
        "#feb0ff",
        "#dd82db",
        "#da6dbd",
        "#ffbadb",
        "#cb6599",
        "#a07e8d",
        "#f36fac",
        "#de5990",
      ],
      selectedColors: [],
      eventColors: {},
      currentEventColors: {},
      minHeighter: 0,
      toLeft: "",
      events: [],
      settings: {
        grid: {
          monthsCount: 0,
          yearsCount: 0,
          offset: 1,
          minCol: 1,
        },
        board: {
          width: 0,
          height: 0,
        },
        date: {
          start: -1000,
          end: 2020,
        },
        scrollbars: {
          width: 20,
        },
        db: {},
        cache: {
          expire: 2 * 24 * 60 * 60 * 1000, // 2 days
        },
        CE: {
          minWidth: 1,
        },
        loading: {
          totalAmount: 12674965,
          percentage: 0,
        },
      },
      gls: {
        items: [],
      },
      client: {
        showYear: -1000,
      },
      showEvents: {
        startYear: -1000,
        endYear: 0,
        minStart: 0,
        maxEnd: 0,
        translate: 0,
        nonContinuousEvents: [],
        continuousEvents: [],
        continuousEventsRow: 0,
        continuousEventHeight: 35,
        continuousEventMarginBottom: 7,
        typeSort: [
          {
            name: "Overview",
            events: [],
          },
          {
            name: "Reign",
            events: [],
          },
          {
            name: "Arabs",
            events: [],
          },
          {
            name: "Viziership",
            events: [],
          },
          {
            name: "Clergy",
            events: [],
          },
          {
            name: "Council",
            events: [],
          },
          {
            name: "West",
            events: [],
          },
          {
            name: "East",
            events: [],
          },
          {
            name: "other",
            events: [],
          },
        ],
      },
      openEvent: {
        show: false,
        event: {
          details: {
            content_eng: "",
            iranica: "",
            tags: [],
            thumbnails: [],
            title_eng: "",
            wikipedia: "",
            type: {
              name_eng: "",
            },
          },
          startDateYear: 0,
          endDateYear: 0,
          startDateMonth: 0,
          endDateMonth: 0,
        },
      },
      temp: {
        nonContinuousEvents: [],
        continuousEvents: [],
      },
      scroll: 0,
      zoom: {
        level: 1,
        maxLevel: 2,
        timer: false,
        debounceTime: 500,
        grids: [
          {
            yearsCount: 1,
            monthsCount: 12,
            offset: 1,
            minCol: 0.08,
          },
          {
            yearsCount: 10,
            monthsCount: 3,
            offset: 1,
            minCol: 0.33,
          },
          {
            yearsCount: 100,
            monthsCount: 1,
            offset: 1,
            minCol: 1,
          },
          {
            yearsCount: 100,
            monthsCount: 15,
            offset: 1,
            minCol: 1,
          },
        ],
      },
      cache: {
        lastTime: new Date(),
      },
      jump: {
        show: false,
        date: 0,
      },
      types: {
        items: [],
        styles: "",
      },

      loading: false,
      tagsExeptions: ["AC"],
      tooltipContainer: "",
      windowWidth: 0,
      aboutPageInfo: {},
    };
  },

  methods: {
    sortByTags() {
      let information = {};
      let dataRegionAndVizirship = {};
      let withoutTags = {};
      let haventConnected = {};
      let notConnected = {};
      let continuousEvents = [];
      // if (this.selectedFilterList && this.selectedFilterList.length > 0) {
      //   this.showEvents.continuousEvents = this.showFilteredEevents.continues;
      // } else {
      //   this.showEvents.continuousEvents = this.showEvents.continuousEvents;
      // }
      this.showFilteredEevents.continues = [];
      this.showFilteredEevents.continues = this.filterContinuesEvent;
      const nonContinuous = this.showEvents.nonContinuousEvents;
      this.showFilteredEevents.continues.forEach((event, index) => {
        ///  اول ایونت هارو بر اساس نام تایپ انگلیسی اونت جدا میکنیم به جز اورویو
        const typeName = event.details.type.name_eng || "withoutType";
        if (typeName != "Overview" && typeName.toLowerCase() != "about") {
          if (!information.hasOwnProperty(typeName)) {
            information[typeName] = [event];
          } else {
            information[typeName].push(event);
          }
        } else if (typeName == "Overview") {
          event.finalPosition.y = 0;
        }
      });
      //

      for (const key in information) {
        //
        if ((key == "Reign" || key == "Arabs") && key != "Viziership") {
          //
          sortByConnected(
            information[key],
            key,
            key.toLowerCase(),
            true,
            this,
            false
          );
        } else if (key != "Viziership") {
          //
          sortByConnected(
            information[key],
            key,
            key.toLowerCase(),
            false,
            this,
            true
          );
        }
      }
      /////////// پایان جستحو بر اساس تایپ
      function sortByConnected(
        events,
        typeName,
        typeOut,
        colorConnected = true,
        objectThis,
        additional
      ) {
        let data = {};
        //
        events.forEach((event) => {
          /// این شرظ اول برای چیدا کردن نام تگ کانکتد اونت هست
          if (event.details && event.details.tags && event.details.tags[0]) {
            /// اینجا براساس نام تگ اونتهارو جدا میکنیم ( پهلوی )
            let lastParent = null;
            let countParent = 0;
            //
            //
            event.details.tags.forEach((e, index, arr) => {
              /// در بعضی از اونت های تایپ حکومت دو پرنت وجود دارد مثل اتابگ که لر یزد و ... دارد هدف ما جدا سازی بر اساس پرنت اخر هست
              if (e.parent && e.parent.name_eng == "connected") {
                lastParent = index;
                countParent++;
              }
              if (lastParent != null && arr.length == index + 1) {
                /// در اینجا مرحله تصمیم گیریست چون به اخرین مفدار ارایه تگس رسیدیم
                if (arr[lastParent] && arr[lastParent].name_eng) {
                  if (!data.hasOwnProperty(arr[lastParent].name_eng)) {
                    if (!objectThis.eventColors[arr[lastParent].name_eng]) {
                      /// این بلاک برای اختصاص دادن رنگ به هر اونت هست
                      let selectedColor =
                        objectThis.randomColors[
                          Math.floor(Math.random(0, 100) * 100)
                        ];
                      /// اگر رنگ تکرای انتخاب شده باشد دوباره سعی مبکند
                      // while (
                      //   objectThis.selectedColors.includes(selectedColor)
                      // ) {
                      //   selectedColor =
                      //     objectThis.randomColors[
                      //       Math.floor(Math.random(0, 100) * 100)
                      //     ];
                      // }
                      objectThis.selectedColors.push(selectedColor);
                      objectThis.eventColors[arr[lastParent].name_eng] = {
                        color: selectedColor,
                      };
                    }
                    if (colorConnected) {
                      // event["highlight"] = `linear-gradient(to bottom, ${
                      //   objectThis.eventColors[arr[lastParent].name_eng].color
                      // } 30%,${
                      //   objectThis.styleData[typeName].background_color
                      // } 30%,${
                      //   objectThis.styleData[typeName].background_color
                      // } 30%)`;
                      // if (countParent > 1) {
                      //   event["highlight"] = `linear-gradient(to bottom, ${
                      //     objectThis.eventColors[arr[lastParent].name_eng].color
                      //   } 30%,${
                      //     objectThis.styleData[typeName].background_color
                      //   } 60%, darkred 100%)`;
                      // }
                    } else if (!colorConnected && countParent > 1) {
                      // event[
                      //   "highlight"
                      // ] = `linear-gradient(to bottom, blue 30%,${objectThis.styleData[typeName].background_color} 30%)`;
                    }
                    data[arr[lastParent].name_eng] = {
                      Reign: [event],
                    };
                  } else {
                    if (colorConnected) {
                      // event["highlight"] = `linear-gradient(to bottom, ${
                      //   objectThis.eventColors[arr[lastParent].name_eng].color
                      // } 30%,${
                      //   objectThis.styleData[typeName].background_color
                      // } 30%,${
                      //   objectThis.styleData[typeName].background_color
                      // } 30%)`;
                      // if (countParent > 1) {
                      //   event[
                      //     "highlight"
                      //   ] = `linear-gradient(to bottom, blue 30%,${objectThis.styleData[typeName].background_color} 30%)`;
                      // }
                    } else if (!colorConnected && countParent > 1) {
                      // event[
                      //   "highlight"
                      // ] = `linear-gradient(to bottom, blue 30%,${objectThis.styleData[typeName].background_color} 30%)`;
                    }
                    data[arr[lastParent].name_eng]["Reign"].push(event);
                  }
                }
              } else if (lastParent == null && arr.length == index + 1) {
                // Havent tags connected
                if (
                  !haventConnected.hasOwnProperty(event.details.content_eng)
                ) {
                  // event[
                  //   "highlight"
                  // ] = `linear-gradient(to bottom, red 30%,${objectThis.styleData[typeName].background_color} 30%)`;
                  haventConnected[event.details.content_eng] = { ...event };
                }
              }
            });
          } else {
            /// اینجا اونت هایی  که تگ  ندارند پبدا میکنیم
            if (!withoutTags.hasOwnProperty(event.details.content_eng)) {
              // event[
              //   "highlight"
              // ] = `linear-gradient(to bottom, black 30%,${objectThis.styleData[typeName].background_color} 30%)`;
              withoutTags[event.details.content_eng] = { ...event };
            }
          }
          //
        });

        if (Object.keys(data).length != 0) {
          if (additional) {
            dataRegionAndVizirship[typeOut] = {
              ...data,
            };
          } else {
            if (!dataRegionAndVizirship[typeName]) {
              dataRegionAndVizirship[typeName] = data;
            }
          }
        }
      }
      /// شروع جستجو بر اساس وزیرها
      if (information["Viziership"]) {
        information["Viziership"].forEach((vizi) => {
          if (vizi.details && vizi.details.tags && vizi.details.tags[0]) {
            let lastParent = null;
            let countParent = 0;
            vizi.details.tags.forEach((e, index, arr) => {
              if (e.parent && e.parent.name_eng == "connected") {
                lastParent = index;
                countParent++;
              }
              if (lastParent != null && arr.length == index + 1) {
                if (dataRegionAndVizirship["Reign"]) {
                  Object.keys(dataRegionAndVizirship["Reign"]).forEach(
                    (reignKey) => {
                      if (reignKey == arr[lastParent].name_eng) {
                        if (
                          !dataRegionAndVizirship["Reign"][
                            reignKey
                          ].hasOwnProperty("Viziership")
                        ) {
                          dataRegionAndVizirship["Reign"][reignKey][
                            "Viziership"
                          ] = [vizi];
                        } else {
                          dataRegionAndVizirship["Reign"][reignKey][
                            "Viziership"
                          ].push(vizi);
                        }
                      } else if (countParent == 0) {
                        if (
                          !notConnected.hasOwnProperty(vizi.details.content_eng)
                        ) {
                          notConnected[vizi.details.content_eng] = { ...vizi };
                        }
                      }
                    }
                  );
                }

                if (dataRegionAndVizirship["Arabs"])
                  Object.keys(dataRegionAndVizirship["Arabs"]).forEach(
                    (reignKey) => {
                      if (reignKey == arr[lastParent].name_eng) {
                        if (
                          !dataRegionAndVizirship["Arabs"][
                            reignKey
                          ].hasOwnProperty("Viziership")
                        ) {
                          dataRegionAndVizirship["Arabs"][reignKey][
                            "Viziership"
                          ] = [vizi];
                        } else {
                          dataRegionAndVizirship["Arabs"][reignKey][
                            "Viziership"
                          ].push(vizi);
                        }
                        // vizi["highlight"] = `linear-gradient(to bottom, ${
                        //   this.eventColors[arr[lastParent].name_eng].color
                        // } 30%,${
                        //   this.styleData["Viziership"].background_color
                        // } 30%,${
                        //   this.styleData["Viziership"].background_color
                        // } 30%)`;
                      } else if (countParent == 0) {
                        if (
                          !notConnected.hasOwnProperty(vizi.details.content_eng)
                        ) {
                          // vizi[
                          //   "highlight"
                          // ] = `linear-gradient(to bottom, yellow 30%,${this.styleData["Viziership"].background_color} 30%)`;
                          notConnected[vizi.details.content_eng] = { ...vizi };
                        }
                      }
                    }
                  );
              } else if (lastParent == null && arr.length == index + 1) {
                /// Havent connected
                if (!haventConnected.hasOwnProperty(vizi.details.content_eng)) {
                  // vizi[
                  //   "highlight"
                  // ] = `linear-gradient(to bottom, red 30%,${this.styleData["Viziership"].background_color} 30%)`;
                  haventConnected[vizi.details.content_eng] = { ...vizi };
                }
              }
            });
          } else {
            // withoutTags
            if (!withoutTags.hasOwnProperty(vizi.details.content_eng)) {
              // vizi[
              //   "highlight"
              // ] = `linear-gradient(to bottom, black 30%,${this.styleData["Viziership"].background_color} 30%)`;
              withoutTags[vizi.details.content_eng] = { ...vizi };
            }
          }
        });
      }
      //

      const heigtSize = 65;
      let lastPosition = heigtSize;
      this.currentEventColors = {};

      if (dataRegionAndVizirship["clergy"]) {
        for (const key in dataRegionAndVizirship["clergy"]) {
          const dataContainer = dataRegionAndVizirship["clergy"][key];
          if (dataContainer.Reign) {
            dataContainer["Reign"].forEach((event, index, arr) => {
              event.finalPosition.y = lastPosition;
              if (arr.length == index + 1) {
                lastPosition += heigtSize;
              }
            });
          }
        }
      }

      if (dataRegionAndVizirship["Reign"]) {
        const reignDataContainer = sortObjectByKeys(
          dataRegionAndVizirship["Reign"]
        );
        for (const key in reignDataContainer) {
          if (reignDataContainer[key]["Reign"]) {
            let colorForSet = this.eventColors[key];
            // this.currentEventColors[key] = { colorForSet };
            let overlapPositionRegin = 0;
            let lastEventRegin = {};
            reignDataContainer[key]["Reign"].forEach((event, index, arr) => {
              event.finalPosition.y = lastPosition;
              if (event.finalPosition.x1 == overlapPositionRegin) {
                event.finalPosition.y = lastPosition + 10;
                lastEventRegin.finalPosition.y =
                  lastEventRegin.finalPosition.y - 10;
              } else {
                event.finalPosition.y = lastPosition;
              }
              overlapPositionRegin = event.finalPosition.x1;
              lastEventRegin = event;
              nonContinuous.forEach((non) => {
                delete non["highlight"];
                non.details.tags.forEach((tag) => {
                  // if (tag.name_eng == key) {
                  //   non["highlight"] = colorForSet.color;
                  // }
                });
              });
              if (arr.length == index + 1) {
                lastPosition += heigtSize;
              }
            });
            if (reignDataContainer[key]["Viziership"]) {
              let overlapPosition = 0;
              let lastEvent = {};
              reignDataContainer[key]["Viziership"].forEach(
                (event, index, vArr) => {
                  if (event.finalPosition.x1 == overlapPosition) {
                    event.finalPosition.y = lastPosition + 10;
                    lastEvent.finalPosition.y = lastEvent.finalPosition.y - 10;
                  } else {
                    event.finalPosition.y = lastPosition;
                  }
                  overlapPosition = event.finalPosition.x1;
                  lastEvent = event;

                  if (vArr.length == index + 1) {
                    lastPosition += heigtSize;
                  }
                }
              );
            }
          }
        }
      }
      if (dataRegionAndVizirship["Arabs"]) {
        const reignDataContainer = sortObjectByKeys(
          dataRegionAndVizirship["Arabs"]
        );
        for (const key in reignDataContainer) {
          if (reignDataContainer[key]["Reign"]) {
            let colorForSet = this.eventColors[key];
            this.currentEventColors[key] = { colorForSet };
            reignDataContainer[key]["Reign"].forEach((event, index, arr) => {
              event.finalPosition.y = lastPosition;
              nonContinuous.forEach((non) => {
                delete non["highlight"];
                non.details.tags.forEach((tag) => {
                  if (tag.name_eng == key) {
                    // non["highlight"] = colorForSet.color;
                  }
                });
              });
              if (arr.length == index + 1) {
                lastPosition += heigtSize;
              }
            });
            if (reignDataContainer[key]["Viziership"])
              reignDataContainer[key]["Viziership"].forEach(
                (event, index, vArr) => {
                  // event[
                  //   "highlight"
                  // ] = `linear-gradient(to bottom, ${colorForSet.color} 30%,${this.styleData["Viziership"].background_color} 30%)`;
                  event.finalPosition.y = lastPosition;
                  if (vArr.length == index + 1) {
                    lastPosition += heigtSize;
                  }
                }
              );
          }
        }
      }

      for (const key in dataRegionAndVizirship) {
        if (key != "Reign" && key != "Arabs" && key != "clergy") {
          for (const key2 in sortObjectByKeys(dataRegionAndVizirship[key])) {
            const dataContainer = sortObjectByKeys(
              dataRegionAndVizirship[key][key2]
            );
            dataContainer["Reign"].forEach((event, index, arr) => {
              event.finalPosition.y = lastPosition;
              if (arr.length == index + 1) {
                lastPosition += heigtSize;
              }
            });
          }
        }
      }
      for (const key in sortObjectByKeys(notConnected)) {
        if (this.selectedFilterList.length > 0) {
          const index = this.showFilteredEevents.continues.findIndex(
            (e) =>
              e.details.content_eng == haventConnected[key].details.content_eng
          );
          this.showFilteredEevents.continues.splice(index, 1);
          continue;
        }

        const event = notConnected[key];
        if (event) {
          event.finalPosition.y = lastPosition;
          lastPosition += heigtSize;
        }
      }
      for (const key in sortObjectByKeys(haventConnected)) {
        if (this.selectedFilterList.length > 0) {
          const index = this.showFilteredEevents.continues.findIndex(
            (e) =>
              e.details.content_eng == haventConnected[key].details.content_eng
          );
          this.showFilteredEevents.continues.splice(index, 1);
          continue;
        }
        const event = haventConnected[key];
        if (event) {
          event.finalPosition.y = lastPosition;
          lastPosition += heigtSize;
        }
      }
      for (const key in sortObjectByKeys(withoutTags)) {
        if (this.selectedFilterList.length > 0) {
          const index = this.showFilteredEevents.continues.findIndex(
            (e) => e.details.content_eng == withoutTags[key].details.content_eng
          );
          this.showFilteredEevents.continues.splice(index, 1);
          continue;
        }

        const event = withoutTags[key];
        if (event) {
          event.finalPosition.y = lastPosition;
          lastPosition += heigtSize;
        }
      }

      this.minHeighter = lastPosition;
      function sortObjectByKeys(o) {
        return Object.keys(o)
          .sort()
          .reduce((r, k) => ((r[k] = o[k]), r), {});
      }
      /// enf of v for that have tags
      //
      //

      ///////////////////////////////////////////////////////////////
    },

    scrollBoard: function () {
      if (this.$refs && this.$refs.board && this.$refs.board.scrollLeft) {
        this.scroll = this.$refs.board.scrollLeft;
        this.client.showYear =
          Math.floor(
            this.scroll / (this.gridYearWidth * this.settings.grid.offset)
          ) *
            this.settings.grid.offset +
          this.settings.date.start;
        this.makeContinuesEventsTransform();
      }
    },
    makeGridlines: function () {
      let start = this.client.showYear,
        end = this.client.showYear + this.settings.grid.yearsCount + 1;
      if (end - 1 > this.settings.date.end) {
        end = this.settings.date.end + 1;
      }

      this.gls.items = [];
      for (let i = start; i < end; i += this.settings.grid.offset) {
        let ival = i;
        this.gls.items.push({
          year: ival,
          width: this.gridYearWidth * this.settings.grid.offset,
          transform: (ival - this.settings.date.start) * this.gridYearWidth,
        });
      }
      if (this.zoom.level == 0) {
        this.toLeft = 0;
      } else {
        this.toLeft = this.gridYearWidth / this.settings.grid.offset;
      }
    },

    buildPage: async function () {
      this.settings.grid.yearsCount =
        this.zoom.grids[this.zoom.level].yearsCount;
      this.settings.grid.monthsCount =
        this.zoom.grids[this.zoom.level].monthsCount;
      this.settings.grid.offset = this.zoom.grids[this.zoom.level].offset;
      this.settings.grid.minCol = this.zoom.grids[this.zoom.level].minCol;
      this.scrollBoard();
      this.makeGridlines();
      this.makeEvents(true);

      this.$store.commit("setLoading", {
        loading: false,
        text: "",
      });
    },
    getAndConvertData: function (e) {
      return new Promise(async (resolve, reject) => {
        let serverEvents = [];
        let lengthData = 0;
        try {
          const { data } = await this.$axios.get("/v1/events", {
            params: {
              /*limit: 100,*/
            },
            onDownloadProgress: (progressEvent) => {
              this.settings.loading.percentage = Math.floor(
                (progressEvent.loaded * 100) / this.settings.loading.totalAmount
              );

              if (this.settings.loading.percentage > 100) {
                this.settings.loading.percentage = 100;
              }
              this.$store.commit("setLoading", {
                loading: true,
                text: this.settings.loading.percentage + "%",
              });
            },
          });
          serverEvents = data.events;
          console.log("*************From Server**************");
          // console.log("total Events", data);
          lengthData = data.events.length;
          console.log("**************************************");
        } catch (e) {
          this.$snotify.error("Error in get data from server.");
          this.$snotify.error(e.response.data.error);
        }

        this.events = [];
        for (let i = 0; i <= lengthData; i++) {
          this.events.push({
            year: i,
            continuousEvents: [],
            nonContinuousEvents: [],
          });
        }

        let startDateYear = 0,
          endDateYear = 0,
          startDateMonth = 0,
          endDateMonth = 0,
          eventIndex = 0,
          aboutData = null,
          event = {};
        for (let item of serverEvents) {
          if (item.type.name_eng.toLowerCase() == "about") {
            aboutData = item;
            this.aboutPageInfo = item;
            this.$store.dispatch("setAboutData", item);
          }
          if (item.draft) continue; /* get year of event */
          if (item.start_date[0] === "-") {
            startDateYear = parseInt(item.start_date.slice(0, 5));
            startDateMonth = parseInt(item.start_date.slice(6, 8));
          } else {
            startDateYear = parseInt(item.start_date.slice(0, 4));
            startDateMonth = parseInt(item.start_date.slice(5, 7));
          }

          // end
          if (item.end_date[0] === "-") {
            endDateYear = parseInt(item.end_date.slice(0, 5));
            endDateMonth = parseInt(item.end_date.slice(6, 8));
          } else {
            endDateYear = parseInt(item.end_date.slice(0, 4));
            endDateMonth = parseInt(item.end_date.slice(5, 7));
          }

          /* push event in proper year*/

          eventIndex = startDateYear - this.settings.date.start;
          event = {
            ...item,
            start_date_year: startDateYear,
            end_date_year: endDateYear,
            start_date_month: startDateMonth,
            end_date_month: endDateMonth,
            content: item.content,
            content_eng: item.content_eng,
            end_date: item.end_date,
            exactitude: item.exactitude,
            id: item.id,
            iranica: item.iranica,
            map: item.map,
            start_date: item.start_date,
            tags: item.tags,
            thumbnails: item.thumbnails,
            title: item.title,
            title_eng: item.title_eng,
            wikipedia: item.wikipedia,
            zoom: item.zoom,
            type: {
              name: item.type.name,
              name_eng: item.type.name_eng,
            },
          };
          try {
            if (item.start_date === item.end_date) {
              this.events[eventIndex].nonContinuousEvents.push(event);
            } else {
              this.events[eventIndex].continuousEvents.push(event);
            }
          } catch (e) {
            this.$snotify.warning("safe error in one events");
          }
        }
        this.addEventsToDb({
          events: JSON.stringify(this.events),
          aboutData: JSON.stringify(aboutData),
          created: new Date(),
        });
        resolve();
      });
    },
    reloadPage: async function () {
      await this.deleteDb();
      location.reload();
    },

    makeEvents: function (init = false) {
      let start = this.client.showYear,
        end = this.client.showYear + this.settings.grid.yearsCount;
      if (end >= this.settings.date.end) {
        end = this.settings.date.end - 1;
      }

      this.showEvents.startYear = start;
      this.showEvents.endYear = end;
      this.showEvents.nonContinuousEvents = [];
      this.showEvents.translateNCE =
        (this.client.showYear - this.settings.date.start - 1) *
        this.gridYearWidth;
      this.makeNonContinuesEvents(start, end);
      this.makeContinuesEvents(start, end);

      if (init) this.makeContinuesEventsTransform();
    },
    makeNonContinuesEvents: function (start, end) {
      for (
        let i = start - this.settings.date.start;
        i < end - this.settings.date.start + 2;
        i++
      ) {
        for (let event of this.events[i].nonContinuousEvents) {
          this.showEvents.nonContinuousEvents.push({
            details: event,
            startDateYear: event.start_date_year,
            endDateYear: event.end_date_year,
            startDateMonth: event.start_date_month,
            endDateMonth: event.end_date_month,
            gridStart:
              this.settings.grid.offset > 1
                ? (event.start_date_year / this.settings.grid.offset -
                    start +
                    1) *
                    this.settings.grid.monthsCount +
                  Math.ceil(
                    (event.start_date_month * this.settings.grid.monthsCount) /
                      12
                  )
                : (event.start_date_year - start + 1) *
                    this.settings.grid.monthsCount +
                  Math.ceil(
                    (event.start_date_month * this.settings.grid.monthsCount) /
                      12
                  ),
            gridEnd:
              this.settings.grid.offset > 1
                ? (event.start_date_year - start + 1) *
                    this.settings.grid.monthsCount +
                  Math.ceil(
                    (event.start_date_month * this.settings.grid.monthsCount) /
                      12
                  ) +
                  1
                : (event.start_date_year - start + 1) *
                    this.settings.grid.monthsCount +
                  Math.ceil(
                    (event.start_date_month * this.settings.grid.monthsCount) /
                      12
                  ) +
                  1,
          });
        }
      }

      this.sortNonContinuesEvents();
    },
    makeContinuesEvents: function (start, end) {
      //this.showEvents.continuousEvents = [];
      let CE = [];
      let minStart = this.settings.date.end,
        maxEnd = this.settings.date.start;
      const preYersFetchValue = this.zoom.grids[this.zoom.level].yearsCount;
      // find events and find start and end of grid
      for (let aYearEvents of this.events) {
        for (let event of aYearEvents.continuousEvents) {
          if (
            event.start_date_year - preYersFetchValue / 4 <= end &&
            event.end_date_year + preYersFetchValue / 4 >= start
          ) {
            CE.push({
              details: event,
              startDateYear: event.start_date_year,
              endDateYear: event.end_date_year,
              startDateMonth: event.start_date_month,
              endDateMonth: event.end_date_month,
              mustRemove: false,
              sortChecked: false,
              finalPosition: {
                x1:
                  (event.start_date_year - this.settings.date.start) *
                    this.gridYearWidth +
                  (Math.ceil(
                    (event.start_date_month * this.settings.grid.monthsCount) /
                      12
                  ) -
                    1) *
                    this.gridMonthWidth,
                x2:
                  (event.end_date_year - this.settings.date.start) *
                    this.gridYearWidth +
                  Math.ceil(
                    (event.end_date_month * this.settings.grid.monthsCount) / 12
                  ) *
                    this.gridMonthWidth,
                y: 0,
              },
              position: {
                x1: 0,
                x2: 0,
              },
              width: 0,
            });

            if (event.start_date_year < minStart)
              minStart = event.start_date_year;
            if (event.end_date_year > maxEnd) maxEnd = event.end_date_year;
          }
        }
      }

      /* remove old events and add new ones*/
      this.temp.continuousEvents = JSON.parse(
        JSON.stringify(this.showEvents.continuousEvents)
      );
      let i, j;
      loop1: for (i = 0; i < this.temp.continuousEvents.length; i++) {
        for (j = 0; j < CE.length; j++) {
          if (CE[j].details.id === this.temp.continuousEvents[i].details.id) {
            CE.splice(j, 1);
            continue loop1;
          }
        }

        this.temp.continuousEvents[i].mustRemove = true;
      }

      for (let event of CE) {
        this.temp.continuousEvents.push(event);
      }

      for (i = 0; i < this.temp.continuousEvents.length; i++) {
        if (this.temp.continuousEvents[i].mustRemove) {
          this.temp.continuousEvents.splice(i, 1);
          i = 0;
        }
        if (
          this.temp.continuousEvents[i] &&
          this.temp.continuousEvents[i].sortChecked
        ) {
          this.temp.continuousEvents[i].sortChecked = false;
        }
      }

      this.showEvents.minStart = minStart;
      this.showEvents.maxEnd = maxEnd;

      this.sortContinuesEvents();
      this.sortByTags();
    },
    makeContinuesEventsTransform: function () {
      /* find all CE translate */
      for (let event of this.showEvents.continuousEvents) {
        // if (event.startDateYear >= 1) {
        //   event.startDateYear - 1;
        // }
        event.position.x1 =
          event.finalPosition.x1 > this.scroll
            ? event.finalPosition.x1
            : this.scroll;
        event.position.x2 = event.finalPosition.x2;
        event.width = event.position.x2 - event.position.x1;

        if (
          event.width <
          this.settings.grid.minCol *
            this.gridYearWidth *
            this.settings.grid.offset
        ) {
          event.width =
            this.settings.grid.minCol *
            this.gridYearWidth *
            this.settings.grid.offset;
          event.position.x1 = event.position.x2 - event.width;
        } else {
        }
      }
    },

    sortNonContinuesEvents: function () {
      this.showEvents.nonContinuousEvents.sort((a, b) => {
        if (a.details.type.name_eng < b.details.type.name_eng) return -1;
        if (a.details.type.name_eng > b.details.type.name_eng) return 1;
      });
    },
    sortContinuesEvents: function () {
      this.temp.continuousEvents.sort((a, b) => {
        if (a.finalPosition.x2 < b.finalPosition.x2) return -1;
        if (a.finalPosition.x2 > b.finalPosition.x2) return 1;
      });

      for (let type of this.showEvents.typeSort) {
        type.events = [];
      }
      this.showEvents.continuousEventsRow = -1;

      loop1: for (let event of this.temp.continuousEvents) {
        for (let type of this.showEvents.typeSort) {
          if (event.details.type.name_eng === type.name) {
            type.events.push(event);
            continue loop1;
          }
        }
        this.showEvents.typeSort[
          this.showEvents.typeSort.length - 1
        ].events.push(event);
      }

      let x2 = 0;
      for (let type of this.showEvents.typeSort) {
        for (let event1 of type.events) {
          if (!event1.sortChecked) {
            event1.sortChecked = true;
            this.showEvents.continuousEventsRow++;
            x2 = event1.finalPosition.x2;
            event1.finalPosition.y =
              this.showEvents.continuousEventsRow *
              (this.showEvents.continuousEventHeight +
                this.showEvents.continuousEventMarginBottom);

            for (let event2 of type.events) {
              if (!event2.sortChecked && event2.finalPosition.x1 >= x2) {
                event2.sortChecked = true;
                x2 = event2.finalPosition.x2;
                event2.finalPosition.y =
                  this.showEvents.continuousEventsRow *
                  (this.showEvents.continuousEventHeight +
                    this.showEvents.continuousEventMarginBottom);
              }
            }
          }
        }
      }

      this.showEvents.continuousEvents = JSON.parse(
        JSON.stringify(this.temp.continuousEvents)
      );
    },

    openEventClick: function (event) {
      this.openEvent.event = event;
      this.openEvent.show = true;
    },

    /* database*/
    getDb: async function () {
      return new Promise((resolve, reject) => {
        let request = window.indexedDB.open("IranHistoryMap", 1);

        request.onerror = (e) => {
          this.$snotify.error("error using db");
          reject("Error");
        };

        request.onsuccess = (e) => {
          resolve(e.target.result);
        };

        request.onupgradeneeded = (e) => {
          let db = e.target.result;

          let objectStore = db.createObjectStore("events", {
            autoIncrement: true,
            keyPath: "id",
          });
        };
      });
    },
    getEventsFromDb: async function () {
      return new Promise((resolve, reject) => {
        let trans = this.db.transaction(["events"], "readonly");
        trans.oncomplete = (e) => {
          console.log("*********Get From Index Db*************");
          if (events && events[0] && events[0].events) {
            // console.log("total Events", JSON.parse(events[0].events));
            if (events[0].aboutData)
              this.$store.dispatch(
                "setAboutData",
                JSON.parse(events[0].aboutData)
              );
          }
          console.log("***************************************");
          resolve(events);
        };

        let store = trans.objectStore("events");
        let events = [];

        store.openCursor().onsuccess = (e) => {
          let cursor = e.target.result;
          if (cursor) {
            events.push(cursor.value);
            cursor.continue();
          }
        };
      });
    },
    addEventsToDb: async function (events) {
      return new Promise((resolve, reject) => {
        let trans = this.db.transaction(["events"], "readwrite");
        trans.oncomplete = (e) => {
          resolve();
        };

        let store = trans.objectStore("events");
        store.clear();
        store.add(events);
      });
    },
    deleteDb: async function () {
      return new Promise((resolve, reject) => {
        let trans = this.db.transaction(["events"], "readwrite");
        trans.oncomplete = (e) => {
          resolve();
        };

        let store = trans.objectStore("events");
        store.clear();
      });
    },

    getTypes: async function () {
      this.types.items = JSON.parse(localStorage.types).items;
      this.makeTypeStyle();
    },
    makeTypeStyle: function () {
      this.types.styles = ``;
      for (let item of this.types.items) {
        this.styleData[item.name_eng] = item;
        this.types.styles += `.type-${item.name_eng}{ background : ${item.background_color}; color: ${item.text_color} } `;
        this.types.styles += `.nc-events .type-${item.name_eng}{ background-image : url("https://dev.iranhistorymap.com/${item.icon}") } `;
        this.types.styles += `.c-events .type-${item.name_eng} .icon{ background-image : url("https://dev.iranhistorymap.com/${item.icon}") } `;
        this.types.styles += `.nc-events .type-${item.name_eng} .content{ background : ${item.background_color} } `;
        this.types.styles += `.nc-events .type-${item.name_eng} .content .type-logo{ background-image : url("https://dev.iranhistorymap.com/${item.icon}") } `;
        this.types.styles += `.nc-events .type-${item.name_eng} .content p{ color : ${item.text_color} } `;
        this.types.styles += ` .open-event .${item.name_eng} { background-color : ${item.background_color}; background-image : url("https://dev.iranhistorymap.com/${item.icon}") } `;
        this.types.styles += ` .toolTip .${item.name_eng} { background-color : ${item.background_color}; background-image : url("https://dev.iranhistorymap.com/${item.icon}") } `;
      }
    },

    changeZoomScroll: function (e) {
      if (!this.zoom.timer) {
        if (e.deltaY > 0) {
          if (this.zoom.level < this.zoom.maxLevel) {
            this.zoom.level++;
          }
        } else {
          if (this.zoom.level > 0) this.zoom.level--;
        }

        this.changeZoom();
        this.zoom.timer = setTimeout(() => {
          this.zoom.timer = false;
        }, this.zoom.debounceTime);
      }
    },
    changeZoomClick: function (e) {
      if (this.zoom.level < this.zoom.maxLevel) {
        this.zoom.level++;
      } else {
        this.zoom.level = 0;
      }
      this.changeZoom();
    },
    changeByText(val) {
      this.zoom.level = val;
      this.changeZoom();
    },
    increaseZoom: function () {
      if (this.zoom.level < this.zoom.maxLevel) {
        this.zoom.level++;
        this.changeZoom();
      }
    },
    decreaseZoom: function () {
      if (this.zoom.level > 0) {
        this.zoom.level--;
        this.changeZoom();
      }
    },
    changeZoom() {
      this.settings.grid.yearsCount =
        this.zoom.grids[this.zoom.level].yearsCount;
      this.settings.grid.monthsCount =
        this.zoom.grids[this.zoom.level].monthsCount;
      this.settings.grid.offset = this.zoom.grids[this.zoom.level].offset;
      this.settings.grid.minCol = this.zoom.grids[this.zoom.level].minCol;

      this.jumpToDate(this.showEvents.startYear);
    },

    jumpToDate: function (year) {
      this.jump.show = false;
      if (this.zoom.level == 1 && year > 0) {
        year--;
      }

      this.scroll = parseInt(
        (year - this.settings.date.start) *
          this.gridYearWidth *
          this.settings.grid.offset
      );
      let s = this.scroll;
      this.$refs.board.scrollLeft = this.scroll;
      this.showEvents.continuousEvents = [];
      this.makeEvents();
      this.makeGridlines();

      setTimeout(() => {
        this.$refs.board.scrollLeft = s;
        this.scrollBoard();
      }, 10);
    },

    convertToText: function (text) {
      return text
        .replace(/<[^>]+>/g, "")
        .replace(/&nbsp;/g, " ")
        .replace(/&lt;/g, "<")
        .replace(/&#60;/g, "<")
        .replace(/&gt;/g, ">")
        .replace(/&#62;/g, ">")
        .replace(/&quot;/g, '"')
        .replace(/&#34;/g, '"')
        .replace(/&#apos;/g, "'")
        .replace(/&#39;/g, "'");
    },

  },

  computed: {
    calcWidth() {
      return (event) => {
        let tempSpace = 0;
        let tempToLeft = 0;

        if (event.startDateYear <= -1) {
          tempSpace = this.gridMonthWidth;
        }
        if (event.startDateYear <= -1 && event.endDateYear >= 0) {
          if (this.zoom.level == 1) {
            tempToLeft = this.toLeft;
          }
        }
        return event.startDateYear <= -1 && event.endDateYear
          ? event.width -
              4 -
              this.gridMonthWidth +
              tempSpace -
              tempToLeft +
              "px"
          : event.width - 4 + tempSpace + "px";
      };
    },
    calcTranslateX() {
      return (event) => {
        let tempToLeft = this.toLeft;
        if (event.startDateYear <= -1 && event.endDateYear >= 0) {
          if (this.zoom.level == 1) {
            tempToLeft = 0;
          }
        }
        if (this.zoom.level == 2 && event.endDateYear >= 0) {
          tempToLeft = 0;
        }
        return (
          "translateX(" +
          (event.position.x1 - (event.endDateYear <= -1 ? 0 : tempToLeft)) +
          "px) translateY(" +
          event.finalPosition.y +
          "px)"
        );
      };
    },
    calcTranslateXNCV() {
      return (event) => {
        let tempToLeft = this.toLeft;
        if (this.zoom.level == 2 && event.endDateYear >= 0) {
          tempToLeft = 0;
        }
        if (this.zoom.level == 1 && event.endDateYear >= 0) {
          // tempToLeft = this.toLeft * 2;
        }
        return (
          "translateX(" + -(event.endDateYear <= -1 ? 0 : tempToLeft) + "px"
        );
      };
    },
    yearsCount: function () {
      return this.settings.date.end - this.settings.date.start + 1;
    },
    gridYearWidth: function () {
      return (
        Math.round(this.settings.board.width) / this.settings.grid.yearsCount
      );
    },
    gridMonthWidth: function () {
      return this.gridYearWidth / this.settings.grid.monthsCount;
    },
    selectedFilterList() {
      return this.$store.getters["getSelectedFilterTypesList"];
    },
    filterContinuesEvent() {
      this.seletedEventsTags = [];
      if (this.selectedFilterList.length > 0) {
        let selected = JSON.parse(JSON.stringify(this.selectedFilterList));
        let vizirships = [];
        let eventList = [];
        selected.push("Overview");
        this.showEvents.continuousEvents.forEach((e) => {
          if (selected.includes(e.details.type.name_eng)) {
            if (e.details.type.name_eng != "Viziership") {
              if (
                e.details &&
                e.details.tags &&
                e.details.tags[0] &&
                e.details.tags[0].name_eng
              ) {
                this.seletedEventsTags.push(e.details.tags[0].name_eng);
              }
              eventList.push(e);
            } else {
              vizirships.push(e);
              // return false;
            }
          }
        });
        vizirships.forEach((e) => {
          if (
            e.details &&
            e.details.tags &&
            e.details.tags[0] &&
            this.seletedEventsTags.includes(e.details.tags[0].name_eng)
          ) {
            eventList.push(e);
          }
        });
        return eventList;
      } else {
        return this.showEvents.continuousEvents;
      }
    },
    filterNonContinuesEvent() {
      if (this.selectedFilterList.length > 0) {
        let selected = JSON.parse(JSON.stringify(this.selectedFilterList));
        return this.showEvents.nonContinuousEvents.filter((e) => {
          if (selected.includes(e.details.type.name_eng)) {
            return e;
          }
        });
      } else {
        return this.showEvents.nonContinuousEvents;
      }
    },
  },

  async mounted() {
    /* calc boar sizing */
    let board = document.getElementById("board");
    this.settings.board = {
      width: board.offsetWidth,
      height: board.offsetHeight,
    };

    window.addEventListener("resize", () => {
      let board = document.getElementById("board");
      this.settings.board = {
        width: board.offsetWidth,
        height: board.offsetHeight,
      };
      this.windowWidth = window.innerWidth / 2;
      this.buildPage();
    });

    if (window.innerWidth < 768) {
      setTimeout(() => {
        this.zoom.level = 1;
        this.zoom.grids[0].monthsCount = 3;
        this.zoom.grids[1].monthsCount = 2;
        this.zoom.grids[2].monthsCount = 1;
        this.zoom.grids[3].yearsCount = 15;
      }, 1000);

      this.showEvents.continuousEventHeight = 25;
      this.showEvents.continuousEventMarginBottom = 4;
    }

    /* load data from cache or get from API*/
    this.db = await this.getDb();
    let eventsDB = await this.getEventsFromDb();

    if (!eventsDB.length) {
      await this.getAndConvertData();
    } else {
      this.cache.lastTime = eventsDB[0].created;
      let createdTime = new Date(eventsDB[0].created).getTime();
      if (createdTime + this.settings.cache.expire < new Date().getTime()) {
        /* check expire time*/
        await this.getAndConvertData();
      } else {
        let temp = await this.getEventsFromDb();
        this.events = JSON.parse(temp[0].events);
      }
    }
    await this.getTypes();

    this.buildPage();
  },

  watch: {
    filterContinuesEvent(val) {
      setTimeout(() => {
        this.sortByTags();
      }, 100);
    },
    "client.showYear": function (val) {
      this.makeGridlines();
      this.makeEvents();
    },
    searchBoxValue(val) {
      this.continuesEventListSearchResult = [];
      this.nonContinuesEventListSearchResult = [];
      if (val == "") {
        return;
      }
      this.events.forEach((e) => {
        e.continuousEvents.forEach((conti) => {
          if (
            (conti.content.toLowerCase().match(val.toLowerCase()) ||
              conti.content_eng.toLowerCase().match(val.toLowerCase()) ||
              conti.title.toLowerCase().match(val.toLowerCase()) ||
              conti.title_eng.toLowerCase().match(val.toLowerCase())) &&
            !conti.draft
          ) {
            this.continuesEventListSearchResult.push(conti);
          }
        });
        e.nonContinuousEvents.forEach((nonCounti) => {
          if (
            (nonCounti.content.toLowerCase().match(val.toLowerCase()) ||
              nonCounti.content_eng.toLowerCase().match(val.toLowerCase()) ||
              nonCounti.title.toLowerCase().match(val.toLowerCase()) ||
              nonCounti.title_eng.toLowerCase().match(val.toLowerCase())) &&
            !nonCounti.draft
          ) {
            this.nonContinuesEventListSearchResult.push(nonCounti);
          }
        });
      });
    },
  },
  created() {
    this.$nextTick(() => {
      this.windowWidth = window.innerWidth / 2;
      this.tooltipContainer = document.body.querySelector("#xxx");
    });
  },
};
</script>

<style lang="scss">
@import "~/assets/scss/master.scss";
.button-jump {
  background-color: #353639;
  border: none;
  color: white;
  padding: 6.5px 16px;
  text-align: center;
  text-decoration: none;
  display: inline-block;
  font-size: 14px;
  cursor: pointer;
  float: left;
  height: 32px;
  border-radius: 4px;
  margin: 0 10px;
  transition: 0.3s;
}
.mr-0 {
  margin-right: 0 !important;
}
@media (max-width: 767.98px) {
  .button-jump {
    background-color: #353639;
    border: none;
    color: white;
    padding: 6.5px 16px;
    text-align: center;
    text-decoration: none;
    display: inline-block;
    font-size: 14px;
    cursor: pointer;
    float: left;
    height: 29px;
    border-radius: 4px;
    margin: 0 10px;
    transition: 0.3s;
  }
}
</style>
