<template>
  <div id="list-page">
    <preload v-if="loading"></preload>
    <template v-else>
      <alert
        v-if="showAlert"
        :close="
          () => {
            showAlert = false;
          }
        "
        :done="deleteSelected('events')"
        type="delete"
        :title="$t('alerts')['delete']"
      ></alert>

      <alert
        v-if="showAlert2"
        :close="
          () => {
            showAlert2 = false;
          }
        "
        :done="deleteEvent"
        type="delete"
        :title="$t('alerts')['delete']"
      ></alert>

      <div class="filters-actions mb-5">
        <div class="filters">
          <div class="search-box">
            <input-group
              v-model="search"
              type="search"
              :label="$t('search')"
            ></input-group>
          </div>

          <div class="dropdown-box">
            <input-group
              type="dropdown2"
              :label="$t('events')['type']"
              :items="types"
              fnLabel="name"
              enLabel="name_eng"
              selector="id"
              @selectorValue="changeType"
              v-model="typeText"
            >
            </input-group>
          </div>

          <div class="dropdown-box">
            <input-group
              type="dropdown2"
              :label="$t('events')['tags']"
              :items="tags"
              fnLabel="name"
              enLabel="name_eng"
              selector="id"
              @selectorValue="changeTag"
              v-model="tagText"
            >
            </input-group>
          </div>

          <div class="date-box">
            <label class="primary-text">{{ $t("events")["start_date"] }}</label>
            <input-group
              type="date"
              :year="startDate[0]"
              :month="startDate[1]"
              :day="startDate[2]"
              v-model="startDate"
            ></input-group>
          </div>

          <div class="date-box">
            <label class="primary-text">{{ $t("events")["end_date"] }}</label>
            <input-group
              type="date"
              :year="endDate[0]"
              :month="endDate[1]"
              :day="endDate[2]"
              v-model="endDate"
            ></input-group>
          </div>

          <div class="reset-filters" @click="resetFilters()">
            {{ $t("public")["resetFilters"] }}
          </div>
        </div>

        <div class="actions">
          <div
            class="action remove"
            @click="showAlert = true"
            v-if="selected.length"
          >
            <img src="~/assets/img/svg/table/remove.svg" />
            {{ $t("events")["deleteTitle"] }}
          </div>

          <nuxt-link to="/events/add" class="action add">
            <img src="~/assets/img/svg/table/add.svg" />
            {{ $t("events")["addTitle"] }}
          </nuxt-link>
        </div>
      </div>

      <preload v-if="loading2"></preload>

      <template v-else>
        <section id="table" class="card">
          <div class="table-header">
            <div class="title select" v-if="userSuper">
              {{ $t("table")["selectAll"] }}
            </div>
            <div class="title" @click="changeSort('title', true)">
              {{ $t("table")["title"] }}
            </div>
            <div class="title type" @click="changeSort('title', true)">
              {{ $t("table")["type"] }}
            </div>

            <div class="title date max-100" @click="changeSort('start_date')">
              {{ $t("table")["startDate"] }}
            </div>
            <div class="title date max-100" @click="changeSort('end_date')">
              {{ $t("table")["endDate"] }}
            </div>
            <div class="title date max-100" @click="changeSort('created')">
              {{ $t("table")["created"] }}
            </div>
            <div class="title date" @click="changeSort('creator', true)">
              {{ $t("table")["creator"] }}
            </div>
            <div class="title date" @click="changeSort('draft', true)">
              {{ $t("table")["status"] }}
            </div>
            <!-- <div class="title action">{{ $t("table")["action"] }}</div> -->
          </div>

          <div class="rows">
            <div
              class="row"
              v-for="(item, index) in items"
              :key="index + 'events list'"
            >
              <div class="item select" v-if="userSuper">
                <input
                  class="chbx"
                  type="checkbox"
                  name="test"
                  @click="selectItem(item.id)"
                />
              </div>

              <div class="item" v-if="item.fastEdit">
                <template v-if="$i18n.locale === 'fa'">
                  <input type="text" class="titleInput" v-model="item.title" />
                </template>
                <template v-else>
                  <input
                    type="text"
                    class="titleInput"
                    v-model="item.title_eng"
                  />
                </template>
              </div>
              <a
                :href="'events/' + item.id"
                target="_blank"
                class="item eventTitle status"
                v-else
              >
                <template v-if="$i18n.locale === 'fa'">
                  {{ item.title }}
                </template>
                <template v-else>
                  {{ item.title_eng }}
                </template>
              </a>
              <a :href="'events/' + item.id" target="_blank" class="item type">
                <template v-if="$i18n.locale === 'fa'">
                  {{ item.type.name }}
                </template>
                <template v-else>
                  {{ item.type.name_eng }}
                </template>
              </a>
              <a
                :href="'events/' + item.id"
                target="_blank"
                class="item date max-100"
              >
                {{ historyConvertTime(item.start_date) }}
              </a>

              <a
                :href="'events/' + item.id"
                target="_blank"
                class="item date max-100"
              >
                {{ historyConvertTime(item.end_date) }}
              </a>
              <a
                :href="'events/' + item.id"
                target="_blank"
                class="item date max-100"
              >
                {{ historyConvertTime(item.created) }}
              </a>
              <a :href="'events/' + item.id" target="_blank" class="item date">
                {{ item.owner.firstname + " " + item.owner.lastname }}
              </a>
              <a :href="'events/' + item.id" target="_blank" class="item date">
                <div class="accent-text" v-if="!item.draft">
                  ({{ $t("table")["draft"] }})
                </div>
                <div class="accent-text" v-else>
                  ({{ $t("table")["published"] }})
                </div>
              </a>
              <!-- <div class="item action" >
                <div
                  v-if="item.fastEdit && userSuper"
                  class="btn-edit success-bg"
                  @click="convertToText(index)"
                >
                  {{ $t("public")["edit"] }}
                </div>
                <div
                  v-if="item.fastEdit"
                  class="btn-edit error-bg"
                  @click="cancelEdit(index)"
                >
                  {{ $t("public")["cancel"] }}
                </div>

                <div v-else class="item actions">
                  <div class="action" @click="convertToInput(index)">
                    {{ $t("table")["fastEdit"] }}
                  </div>
                  <span />
                  <nuxt-link
                    :to="{ name: 'events-id', params: { id: item.id } }"
                    target="_blank"
                    class="action"
                  >
                    {{ $t("public")["edit"] }}
                  </nuxt-link>
                  <span />
                  <div
                    class="action"
                    @click="
                      deleteId = item.id;
                      showAlert2 = true;
                    "
                  >
                    {{ $t("public")["delete"] }}
                  </div>
                </div>
              </div> -->
            </div>
          </div>

          <div class="table-footer">
            <div class="buttons">
              <svg
                @click="nextPage"
                width="7"
                height="10"
                viewBox="0 0 7 10"
                fill="none"
                xmlns="http://www.w3.org/2000/svg"
              >
                <path
                  class="multi-stroke"
                  d="M1.40527 9.25293L5.60527 4.95288L1.40527 0.75293"
                  stroke-miterlimit="10"
                  stroke-linecap="round"
                  stroke-linejoin="round"
                />
              </svg>
              <input
                type="text"
                class="pageInput"
                v-model="page"
                @keyup.enter="getData()"
              />
              <svg
                @click="prePage"
                width="6"
                height="10"
                viewBox="0 0 6 10"
                fill="none"
                xmlns="http://www.w3.org/2000/svg"
              >
                <path
                  class="multi-stroke"
                  d="M5.19189 0.76123L0.991898 5.06128L5.19189 9.26123"
                  stroke-miterlimit="10"
                  stroke-linecap="round"
                  stroke-linejoin="round"
                />
              </svg>
            </div>
            <div class="counter">
              <span class="number">{{ page }} </span>
              <span class="dash"> - </span>
              <span class="total"> {{ totalPage }}</span>
            </div>
            <div class="per-page">
              <span>{{ $t("table")["countInPage"] }}</span>
              <div class="dropdown">
                <svg
                  width="7"
                  height="4"
                  viewBox="0 0 7 4"
                  fill="none"
                  xmlns="http://www.w3.org/2000/svg"
                >
                  <path
                    class="multi-stroke"
                    d="M1.05078 0.76123L3.55078 3.26123L6.05078 0.76123"
                    stroke="#909090"
                    stroke-linecap="round"
                    stroke-linejoin="round"
                  />
                </svg>

                <span>{{ count }}</span>

                <div class="menu card">
                  <div class="option" @click="count = 10">10</div>
                  <div class="option" @click="count = 20">20</div>
                  <div class="option" @click="count = 50">50</div>
                  <div class="option" @click="count = 50">100</div>
                </div>
              </div>
            </div>
            <div class="total">
              <span>{{ $t("table")["total"] }}</span>
              {{ totalCount }}
            </div>
          </div>
        </section>
      </template>
    </template>
  </div>
</template>

<script>
import preload from "~/components/Preload.vue";
import alert from "~/components/Alert";
import inputGroup from "~/components/Input.vue";
import Button from "@/components/Button";
import Input from "@/components/Input";

export default {
  components: {
    Input,
    Button,
    alert,
    preload,
    inputGroup,
  },

  data() {
    return {
      loading: true,
      loading2: false,
      count: 10,
      page: 1,
      totalPage: 0,
      sort: "-created",
      search: "",
      timer: {},
      time: 600,
      totalCount: 0,

      selected: [],
      items: [],

      types: [],
      typeText: "",
      type: {},

      tags: [],
      tagText: "",
      tag: {},
      startDate: ["", "", ""],
      endDate: ["", "", ""],

      titleCopy: "",
      titleEnCopy: "",

      showAlert: false,
      showAlert2: false,
      deleteId: "",
    };
  },

  methods: {
    getData: async function () {
      this.loading2 = true;
      this.unCheck();

      try {
        const { data } = await this.$axios.get("/v1/events", {
          params: {
            q: this.search,
            page: this.page,
            type: this.type,
            tag: this.tag,
            start_date:
              this.startDate[0] +
              "-" +
              this.startDate[1] +
              "-" +
              this.startDate[2],
            end_date:
              this.endDate[0] + "-" + this.endDate[1] + "-" + this.endDate[2],
            limit: this.count,
            sort: this.sort,
          },
          headers: { Authorization: `Bearer ${this.$store.state.user.token}` },
        });
        this.items = data.events;
        console.log(this.items, "items");
        this.totalCount = data.total_count;
        this.totalPage = Math.ceil(this.totalCount / this.count);

        //fast edit
        for (let item of this.items) {
          item.fastEdit = false;
        }
      } catch (e) {
        this.$snotify.error(this.$t("alerts")["error"]);
        this.$snotify.error(e.response.data.error);
      }

      /*window.scrollTo(0, 0);*/
      this.loading = false;
      this.loading2 = false;
    },
    // selectItem: function (id) {
    //   let flag = true;
    //   for (let i = 0; i < this.selected.length; i++) {
    //     if (this.selected[i] === id) {
    //       this.selected.splice(i, 1);
    //       flag = 0;
    //     }
    //   }
    //   if (flag) {
    //     this.selected.push(id);
    //   }
    // },
    nextPage: function () {
      if (this.page + 1 <= this.totalPage) {
        this.page++;
        this.getData();
      }
    },
    prePage: function () {
      if (this.page - 1 > 0) {
        this.page--;
        this.getData();
      }
    },
    deleteEvent: async function () {
      this.showAlert2 = false;
      this.loading2 = true;

      try {
        const { data } = await this.$axios.delete(
          "/v1/events/" + this.deleteId,
          {
            params: {},
            headers: {
              Authorization: `Bearer ${this.$store.state.user.token}`,
            },
          }
        );
      } catch (e) {
        this.$snotify.error(this.$t("alerts")["error"]);
        this.$snotify.error(e.response.data.error);
      }

      this.getData();
      this.loading2 = false;
    },

    changeType: function (type) {
      this.type = type;
      this.getData();
    },
    changeTag: function (tag) {
      this.tag = tag;
      this.getData();
    },
    convertToInput: function (index) {
      this.items[index].fastEdit = true;
      this.titleCopy = this.items[index].title;
      this.titleEnCopy = this.items[index].title_eng;
      this.items.push([]);
      this.items.pop();
    },
    convertToText: async function (index) {
      this.items[index].fastEdit = false;

      this.btnLoading = true;

      try {
        let config = {
          headers: { Authorization: `Bearer ${this.$store.state.user.token}` },
        };

        let tagIds = [];

        for (let item of this.items[index].tags) {
          tagIds.push(item.id);
        }

        let data = {
          title: this.items[index].title,
          title_eng: this.items[index].title_eng,

          start_date: this.items[index].start_date.split("T")[0],
          end_date: this.items[index].end_date.split("T")[0],
          content: this.items[index].content,
          content_eng: this.items[index].content_eng,
          type_id: this.items[index].type.id,
          exactitude: this.items[index].exactitude,
          zoom: this.items[index].zoom,
          tag_ids: tagIds,
          draft: this.items[index].draft,
          thumbnails: this.items[index].thumbnails
            ? this.items[index].thumbnails
            : [],
        };

        const respond = await this.$axios.$put(
          "/v1/events/" + this.items[index].id,
          data,
          config
        );
        this.$snotify.success(this.$t("alerts")["success"]);
      } catch (e) {
        this.$snotify.error(this.$t("alerts")["error"]);
        this.$snotify.error(e.response.data.error);
      }

      this.btnLoading = false;

      this.items.push([]);
      this.items.pop();
    },
    cancelEdit: function (index) {
      this.items[index].title = this.titleCopy;
      this.items[index].title_eng = this.titleEnCopy;
      this.items[index].fastEdit = false;
      this.items.push([]);
      this.items.pop();
    },

    resetFilters() {
      this.typeText = "";
      this.tagText = "";
      this.tag = "";
      this.type = "";
      this.search = "";
      this.startDate = ["", "", ""];
      this.endDate = ["", "", ""];
    },
  },
  watch: {
    count: function () {
      this.getData();
    },
    search: function () {
      if (this.time === 600) {
        this.timer = setInterval(() => {
          this.time -= 100;
          if (this.time < 0) {
            clearInterval(this.timer);
            this.time = 600;
            this.getData();
          }
        }, 100);
      }
      this.time = 500;
    },
    startDate: function () {
      if (this.time === 600) {
        this.timer = setInterval(() => {
          this.time -= 100;
          if (this.time < 0) {
            clearInterval(this.timer);
            this.time = 600;
            this.getData();
          }
        }, 100);
      }
      this.time = 500;
    },
    endDate: function () {
      if (this.time === 600) {
        this.timer = setInterval(() => {
          this.time -= 100;
          if (this.time < 0) {
            clearInterval(this.timer);
            this.time = 600;
            this.getData();
          }
        }, 100);
      }
      this.time = 500;
    },
  },

  async mounted() {
    this.getData();

    let data = await this.$axios.get("/v1/etypes?sort=name_eng", {
      headers: { Authorization: `Bearer ${this.$store.state.user.token}` },
    });
    this.types = data.data.etypes;

    let data2 = await this.$axios.get("/v1/tags?sort=name_eng", {
      headers: { Authorization: `Bearer ${this.$store.state.user.token}` },
    });
    this.tags = data2.data.tags;
  },
};
</script>

<style lang="scss" scoped>
.filters {
  width: 75% !important;
  display: flex;
  flex-wrap: wrap;
  align-items: center;

  .search-box {
    width: 30%;
    margin-top: 15px;
    margin-right: 25px;
  }

  .dropdown-box,
  .date-box,
  .reset-filters {
    width: 30% !important;
    margin-top: 15px;
    margin-right: 25px;
  }

  .reset-filters {
    color: var(--color-accent);
    cursor: pointer;
  }
}

.btn-edit {
  border-radius: 5px;
  padding: 5px 5px;
  margin: 5px auto;
  width: 100px;
  color: white;
}

.item .titleInput {
  width: 90%;
  border-radius: 5px;
  padding: 5px;
}

.max-100 {
  max-width: 100px !important;
}
.pageInput {
  direction: ltr;
}
</style>
