<template>
  <div id="list-page">
    <preload v-if="loading"></preload>
    <template v-else>
      <alert
        v-if="showAlert"
        :close="() => (showAlert = false)"
        :done="deleteSelected('comments')"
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
        </div>

        <div class="actions">
          <transition name="fade">
            <div
              class="btn-box error-bg"
              v-if="selected.length"
              @click="showAlert = true"
            >
              {{ $t("public")["delete"] }}
            </div>
          </transition>
          <nuxt-link to="comments/add" class="btn-box accent-bg mrl-3">{{
            $t("add")
          }}</nuxt-link>
        </div>
      </div>

      <preload v-if="loading2"></preload>

      <template v-else>
        <section id="table" class="card">
          <div class="table-header">
            <div class="title select"  v-if="userSuper">{{ $t("table")["selectAll"] }}</div>
            <div class="title" @click="changeSort('title')">
              {{ $t("table")["name"] }}
            </div>
            <div class="title" @click="changeSort('created')">
              {{ $t("table")["date"] }}
            </div>
          </div>

          <div class="rows">
            <div
              class="row"
              v-for="(item, index) in items"
              :key="index + 'comments list'"
            >
              <div class="item select" v-if="userSuper">
                <input
                  class="chbx"
                  type="checkbox"
                  name="test"
                  @click="selectItem(item.id)"
                />
              </div>

              <nuxt-link
                to="{name: 'tags-id',params:{id: item.id}}"
                class="item"
              >
                <template>
                  {{ item.title }}
                </template>
              </nuxt-link>

              <nuxt-link
                :to="{ name: 'comments-id', params: { id: item.id } }"
                class="item"
              >
                {{ convertTime(item.created, $i18n.locale) }}
              </nuxt-link>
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
              <input type="text" v-model="page" @keyup.enter="getData()" />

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
                  <div class="option" @click="count = 30">30</div>
                  <div class="option" @click="count = 50">50</div>
                  <div class="option" @click="count = 100">100</div>
                </div>
              </div>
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

export default {
  components: {
    alert,
    preload,
    inputGroup,
  },

  data() {
    return {
      loading: true,
      loading2: false,
      count: 30,
      page: 1,
      totalPage: 0,
      sort: "-created",
      search: "",
      timer: {},
      time: 600,

      selected: [],
      items: [],

      showAlert: false,
    };
  },

  methods: {
    getData: async function () {
      this.loading2 = true;
      this.unCheck();
      try {
        const { data } = await this.$axios.get("/v1/comments", {
          params: {
            q: this.search,
            page: this.page,
            limit: this.count,
            sort: this.sort,
          },
          headers: { Authorization: `Bearer ${this.$store.state.user.token}` },
        });

        this.items = data.comments;
        this.total = data.total_count;
        this.totalPage = Math.ceil(this.total / this.count);
      } catch (e) {
        this.$snotify.error(this.$t("alerts")["error"]);
        this.$snotify.error(e.response.data.error);
      }

      window.scrollTo(0, 0);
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
  },

  mounted() {
    this.getData();
  },
};
</script>

<style lang="scss" scoped>
</style>
