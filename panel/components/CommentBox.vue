<template>
  <div class="container">
    <div class="content">
      <div class="comments">
        <div class="no-comment" v-if="comments.length == 0">
          {{ $t("comments")["noComment"] }}
        </div>
        <div
          class="comment"
          v-for="(item, index) in comments"
          :key="index + 'comments'"
        >
          <div class="item">
            <div class="icon"></div>
            <div class="texts">
              <div class="owner">
                <div>
                  {{ item.owner.firstname + " " + item.owner.lastname }}
                </div>
                <div class="del" @click="delComment(item.id, index)">
                  &times;
                </div>
              </div>
              <div class="title-comment">{{ item.title }}</div>
              <div class="description" v-html="item.description"></div>
              <div class="title date">
                {{ convertTime(item.created, $i18n.locale) }}
              </div>
            </div>
          </div>
        </div>
      </div>
      <div class="input-title">
        <div class="input-box">
          <input-group
            v-model="title"
            type="text"
            :label="$t('table')['title']"
          ></input-group>
        </div>
      </div>
      <div class="input-box">
        <input-group
          v-model="comment"
          type="text"
          :label="$t('comments')['addComment']"
        ></input-group>
      </div>
      <button-component
        :text="$t('comments')['add']"
        type="auth"
        @click.native="addComment('aa')"
      ></button-component>
    </div>
  </div>
</template>

<script>
import buttonComponent from "~/components/Button.vue";
import inputGroup from "~/components/Input.vue";

export default {
  data() {
    return {
      comment: "",
      title: "",
    };
  },
  components: {
    "button-component": buttonComponent,
    "input-group": inputGroup,
  },
  props: {
    comments: {
      type: Array,
      default: [
        "dawdadwdawdadwdawdadwdawdadwdawdadw dawdadw   dawdadwdawdadwdawdadwdawdadw dawdadwdawdadw dawdadwdawdadwdawdadw dawdadwdawdadwdawdadw dawdadwdawdadwdawdadw dawdadwdawdadw",
        "kadiwjai dwhaudahduaw ajwbduwbda ahbwdyd abwubu kadiwjai dwhaudahduaw ajwbduwbda ahbwdyd abwubukadiwjai dwhaudahduaw ajwbduwbda ahbwdyd abwubukadiwjai dwhaudahduaw ajwbduwbda ahbwdyd abwubukadiwjai dwhaudahduaw ajwbduwbda ahbwdyd abwubukadiwjai dwhaudahduaw ajwbduwbda ahbwdyd abwubu",
      ],
    },
    userId: {
      type: String,
      default: "",
    },
    eventId: {
      type: String,
      default: "",
    },
  },
  methods: {
    async addComment(eventId) {
      console.log(this.eventId, "aaa", this.userId);
      try {
        let config = {
          headers: { Authorization: `Bearer ${this.$store.state.user.token}` },
        };
        const respond = await this.$axios.$post(
          "/v1/comments",
          {
            event_id: this.eventId,
            title: this.title,
            description: this.comment,
          },
          config
        );

        console.log(respond, "comments");
        this.comments.unshift(respond.comment);
        this.comment = "";
        this.title = "";
      } catch (e) {}
    },
    async delComment(commentId, index) {
      console.log(commentId, index);
      try {
        await this.$axios.delete(`/v1/comments/` + commentId, {
          headers: {
            Authorization: `Bearer ${this.$store.state.user.token}`,
          },
        });
        this.comments.splice(index, 1);
      } catch (error) {}
    },
  },
};
</script>

<style lang="scss" scoped>
.container {
  width: 100%;
  margin: 2% 0;
  padding: 1% 0;
  border-radius: 5px;

  background-color: white;
  & .content {
    width: 98%;
    margin: 0% auto;
  }
  .comments {
    background-color: white;
    width: 100%;
    border: 1px solid rgb(216, 211, 211);
    border-radius: 5px;
    min-height: 15vh;
    margin-bottom: 1%;
    padding: 5px 8px;
    .comment {
      .item {
        display: flex;
        justify-content: flex-start;
        align-items: center;
        background-color: var(--color-input-bg);
        border-bottom: 1px solid var(--color-text-primary);
        color: var(--color-text-primary);
        padding: 5px;
        padding-bottom: 31.5px;
        & .icon {
          width: 50px;
          height: 50px;
          background-color: darkred;
          border-radius: 100%;
          margin: 0 1%;
          min-width: 50px;
          min-height: 50px;
        }

        & .texts {
          width: 100%;
          overflow: auto;
          .owner {
            color: var(--color-text-primary);
            display: flex;
            justify-content: space-between;
            align-items: center;
            & .del {
              color: darkred;
              font-size: 40px;
              font-weight: bold;
              cursor: pointer;
            }
          }
          .title-comment {
            color: var(--color-text-primary);
          }
          .date {
            font-size: 13px;
            font-weight: normal;
            letter-spacing: 2px;
          }
        }
      }
      &:last-child {
        & .item {
          border-bottom: 0px solid #d8d3d3;
        }
      }
    }
  }
  & textarea {
    width: 100%;
  }
  & .input-title {
    width: 20%;
  }
  button {
    width: 15%;
  }
}
</style>