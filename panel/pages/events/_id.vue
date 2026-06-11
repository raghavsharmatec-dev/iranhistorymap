<template>
  <div id="art-work">
    <!--<alert></alert>-->

    <preload v-if="loading"></preload>

    <section id="main" v-else>
      <!-- <div class="title">{{ $t('events')['editTitle'] }}</div>
      <div class='subtitle'>{{ $t('events')['subtitle'] }}</div> -->

      <div class="inputs">
        <div class="input-col">
          <div class="input-box">
            <label>{{ $t("events")["title_eng"] }}</label>
            <input-group
              class="mrl-4"
              v-model="title_eng"
              type="text"
              :label="$t('events')['title_eng']"
            ></input-group>
          </div>

          <div class="input-box">
            <label>{{ $t("events")["title"] }}</label>
            <input-group
              class="mrl-4"
              v-model="title"
              type="text"
              :label="$t('events')['title']"
            ></input-group>
          </div>

          <div class="input-box">
            <label>{{ $t("events")["start_date"] }}</label>
            <div class="date-input mrl-4">
              <input-group
                type="date"
                :year="start_date[0]"
                :month="start_date[1]"
                :day="start_date[2]"
                v-model="start_date"
              ></input-group>
            </div>
          </div>

          <div class="input-box">
            <label>{{ $t("events")["end_date"] }}</label>
            <div class="date-input mrl-4">
              <input-group
                type="date"
                :year="end_date[0]"
                :month="end_date[1]"
                :day="end_date[2]"
                v-model="end_date"
              ></input-group>
            </div>
          </div>

          <div class="input-box">
            <label>{{ $t("events")["type"] }}</label>
            <input-group
              class="mrl-4"
              type="dropdown2"
              :items="types"
              fnLabel="name"
              enLabel="name_eng"
              selector="id"
              @selectorValue="changeType"
              v-model="typeText"
              :label="$t('events')['type']"
            >
            </input-group>
          </div>

          <!-- <div class='input-box'>
          <label>{{ $t('events')['exactitude'] }}</label>
          <input-group class='mrl-4'
          type="dropdown2"
          :items="exactitudes"
          fnLabel="name"
          enLabel="name_eng"
          selector="id"
          v-model=exactitude
          :label="$t('events')['exactitude']"
          >
        </input-group>
      </div> -->
        </div>

        <div class="input-col mrl-4">
          <!-- <div class="input-box">
            <label>{{ $t("events")["zoom"] }}</label>
            <input-group
              class="mrl-4"
              type="dropdown2"
              :items="zooms"
              fnLabel="name"
              enLabel="name_eng"
              selector="id"
              v-model="zoom"
              :label="$t('events')['zoom']"
            >
            </input-group>
          </div> -->

          <div class="input-box">
            <label>{{ $t("events")["tags"] }}</label>
            <input-group
              class="mrl-4 half-input"
              type="dropdown2"
              :items="tags"
              fnLabel="name"
              enLabel="name_eng"
              selector="id"
              @selectorValue="addTag"
              v-model="tag"
              :label="$t('events')['tags']"
            >
            </input-group>
          </div>

          <div class="input-box" v-if="selectedtags.length">
            <label></label>
            <div class="chipses mrl-4">
              <div
                class="chips"
                v-for="(tag, index) in selectedtags"
                @click="removeTag(index)"
                :key="index + 'edit event'"
              >
                {{ tag }}
              </div>
            </div>
          </div>

          <div class="input-box">
            <label>{{ $t("events")["thumbnails"] }}</label>
            <gallery
              :submit="getThumbnails"
              type="multiple"
              class="mrl-4"
              :picturesIdProp="thumbnails"
            ></gallery>
          </div>

          <div class="input-box">
            <label>{{ $t("events")["map"] }}</label>
            <gallery
              :submit="getMap"
              type="single"
              class="mrl-4"
              :picturesIdProp="map"
            ></gallery>
          </div>

          <div class="input-box">
            <label>{{ $t("events")["iranica"] }}</label>
            <input-group
              class="mrl-4"
              v-model="iranica"
              type="text"
              :label="$t('events')['iranica']"
            ></input-group>
          </div>
          <div class="input-box">
            <label>{{ $t("events")["biranica"] }}</label>
            <input-group
              class="mrl-4"
              v-model="biranica"
              type="text"
              :label="$t('events')['biranica']"
            ></input-group>
          </div>

          <div class="input-box">
            <label>{{ $t("events")["wikipedia"] }}</label>
            <input-group
              class="mrl-4"
              v-model="wikipedia"
              type="text"
              :label="$t('events')['wikipedia']"
            ></input-group>
          </div>

          <div class="input-box">
            <label>{{ $t("events")["status"] }}</label>
            <div class="form-group mrl-4" style="display: flex">
              <label class="radio-container mrl-4">
                <input
                  type="radio"
                  checked="checked"
                  name="radio"
                  v-model="draft"
                  v-bind:value="true"
                />
                <span class="checkmark"></span>
                {{ $t("events")["draft"] }}
              </label>
              <label
                class="radio-container mrl-4"
                v-if="
                  userRole.name != 'Contributer' && userRole.name != 'Editor'
                "
              >
                <input
                  type="radio"
                  checked="checked"
                  name="radio"
                  v-model="edited"
                  v-bind:value="true"
                />
                <span class="checkmark"></span>
                {{ $t("events")["edited"] }}
              </label>

              <label
                class="radio-container mrl-4"
                v-if="userRole.name != 'Contributer'"
              >
                <input
                  type="radio"
                  checked="checked"
                  name="radio"
                  v-model="draft"
                  v-bind:value="false"
                />
                <span class="checkmark"></span>
                {{ $t("events")["release"] }}
              </label>
            </div>
          </div>
        </div>
      </div>

      <div class="editors">
        <label>{{ $t("events")["content_eng"] }}</label>
        <ckeditor v-model="content_eng"></ckeditor>

        <label>{{ $t("events")["content"] }}</label>
        <ckeditor v-model="content" :config="editorConfig"></ckeditor>
      </div>
      <CommentBox
        :comments="comments"
        :eventId="ID"
      />
      <div class="buttons">
        <button-component
          :text="$t('public')['edit']"
          type="auth"
          :preload="btnLoading"
          @click.native="submit()"
        ></button-component>
        <button-component
          :text="$t('public')['cancel']"
          type="white"
          :preload="loading"
          @click.native="$router.back()"
        ></button-component>
      </div>
    </section>
  </div>
</template>

<script>
import inputGroup from "~/components/Input.vue";
import buttonComponent from "~/components/Button.vue";
import preload from "~/components/Preload.vue";
import gallery from "~/components/Gallery.vue";
export default {
  layout: "default",
  components: {
    "input-group": inputGroup,
    "button-component": buttonComponent,
    preload: preload,
    gallery: gallery,
  },

  data() {
    return {
      title: "",
      title_eng: "",

      content: "",
      content_eng: "",

      start_date: ["", "", ""],
      end_date: ["", "", ""],

      exactitude: "",
      exactitudes: "",

      zoom: "",
      zooms: "",

      types: "",
      typeText: "",
      type_id: "",

      tags: "",
      tag: "",
      selectedtags: [],
      tagsID: [],

      draft: false,

      thumbnails: [],

      map: "",

      iranica: "",
      biranica: "",
      wikipedia: "",

      loading: false,
      btnLoading: false,

      ID: "",

      editorConfig: {
        contentsLangDirection: "rtl",
      },
      comments: [],
      edited:false
    };
  },

  methods: {
    buildPage: async function () {
      this.loading = true;

      try {
        const types = await this.$axios.get("/v1/etypes?sort=name_eng");
        this.types = types.data.etypes;

        const tags = await this.$axios.get("/v1/tags?sort=name_eng");
        this.tags = tags.data.tags;

        // get this event
        const eventRes = await this.$axios.get("/v1/events/" + this.ID);
        const { data } = await this.$axios.get("/v1/comments", {
          event: this.ID,
        });
        this.comments = data.comments;
        let event = eventRes.data.event;
        console.log(event, "event");
        this.title = event.title;
        this.title_eng = event.title_eng;

        this.exactitude = event.exactitude;
        this.zoom = event.zoom;
        this.thumbnails = event.thumbnails;
        this.draft = event.draft;
        this.content = event.content;
        this.content_eng = event.content_eng;
        this.map = event.map;
        this.iranica = event.iranica;
        this.wikipedia = event.wikipedia;

        this.selectedtags = [];
        this.type_id = event.type.id;

        if (this.$i18n.locale === "fa") {
          this.typeText = event.type.name;

          for (let item of event.tags) {
            this.selectedtags.push(item.name);
            this.tagsID.push(item.id);
          }
        } else {
          this.typeText = event.type.name_eng;

          for (let item of event.tags) {
            this.selectedtags.push(item.name_eng);
            this.tagsID.push(item.id);
          }
        }

        let start_date = this.historyConvertTime(event.start_date);
        start_date = start_date.split("-");
        if (start_date.length === 4) {
          start_date = ["-" + start_date[1], start_date[2], start_date[3]];
        }
        this.start_date = start_date;

        let end_date = this.historyConvertTime(event.end_date);
        end_date = end_date.split("-");
        if (end_date.length === 4) {
          end_date = ["-" + end_date[1], end_date[2], end_date[3]];
        }
        this.end_date = end_date;
      } catch (e) {
        this.$snotify.error(this.$t("alerts")["error"]);
        this.$snotify.error(e.response.data.error);
      }

      this.loading = false;
    },

    submit: async function () {
      this.btnLoading = true;

      try {
        let config = {
          headers: { Authorization: `Bearer ${this.$store.state.user.token}` },
        };

        let data = {
          title: this.title,
          title_eng: this.title_eng,
          content: this.content,
          content_eng: this.content_eng,
          start_date:
            this.start_date[0] +
            "-" +
            this.start_date[1] +
            "-" +
            this.start_date[2],
          end_date:
            this.end_date[0] + "-" + this.end_date[1] + "-" + this.end_date[2],
          type_id: this.type_id,
          exactitude: this.exactitude,
          zoom: this.zoom,
          tag_ids: this.tagsID,
          draft: this.draft,
          thumbnails: this.thumbnails,
          map: this.map,
          iranica: this.iranica,
          wikipedia: this.wikipedia,
        };

        const respond = await this.$axios.$put(
          "/v1/events/" + this.ID,
          data,
          config
        );
        this.$snotify.success(this.$t("alerts")["success"]);
        this.$router.push({
          path: "/events",
        });
      } catch (e) {
        this.$snotify.error(this.$t("alerts")["error"]);
        this.$snotify.error(e.response.data.error);
      }

      this.btnLoading = false;
    },

    changeType(id) {
      this.type_id = id;
    },

    addTag(id) {
      this.selectedtags.push(this.tag);
      this.tagsID.push(String(id));
      this.tag = "";
    },

    removeTag(index) {
      this.selectedtags.splice(index, 1);
      this.tagsID.splice(index, 1);
    },

    getThumbnails(ids) {
      this.thumbnails = ids;
    },

    getMap(id) {
      this.map = id[0];
    },
  },

  mounted() {
    this.ID = this.$route.params.id;
    this.buildPage();

    this.exactitudes = [
      {
        name: "A",
        name_eng: "A",
        id: "A",
      },

      {
        name: "B",
        name_eng: "B",
        id: "B",
      },

      {
        name: "C",
        name_eng: "C",
        id: "C",
      },
      {
        name: "D",
        name_eng: "D",
        id: "D",
      },
    ];

    this.zooms = [
      {
        name: "1",
        name_eng: "1",
        id: "1",
      },

      {
        name: "2",
        name_eng: "2",
        id: "2",
      },

      {
        name: "3",
        name_eng: "3",
        id: "3",
      },
      {
        name: "4",
        name_eng: "4",
        id: "4",
      },

      {
        name: "5",
        name_eng: "5",
        id: "5",
      },

      {
        name: "6",
        name_eng: "6",
        id: "6",
      },

      {
        name: "7",
        name_eng: "7",
        id: "7",
      },

      {
        name: "8",
        name_eng: "8",
        id: "8",
      },

      {
        name: "9",
        name_eng: "9",
        id: "9",
      },

      {
        name: "10",
        name_eng: "10",
        id: "10",
      },
    ];
  },

  watch: {},
};
</script>

<style lang="scss" scoped>
@import "assets/style/_style";

.chipses {
  .chips {
    padding: 0px 7px !important;
    height: 30px;
    display: flex;
    align-items: center;
  }
}

.date-input {
  display: flex;
  flex-grow: 1;
}
</style>
