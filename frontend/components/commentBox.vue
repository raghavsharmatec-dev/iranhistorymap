<template>
  <div class="comment-container">
    <div class="header">Comment :</div>
    <div class="input-container">
      <input
        type="text"
        class="input"
        v-model="titleInput"
        placeholder="Title"
      />
      <textarea
        type="text"
        v-model="comment"
        class="input"
        rows="6"
        placeholder="Comment"
      ></textarea>
      <div class="message" ref="message">Comment Successfully Added</div>
    </div>
    <div class="btn-group">
      <button class="button" @click="addComment">
        <span>Comment Added</span>
      </button>
    </div>
  </div>
</template>

<script>
export default {
  props: {
    eventId: {
      type: [String, Number],
      required: true,
    },
    title: {
      type: String,
      default: "",
    },
  },
  computed: {
    token() {
      return this.$store.getters["getToken"];
    },
  },
  data() {
    return {
      comment: "",
      titleInput: "",
    };
  },
  methods: {
    async addComment() {
      if (!this.token) {
        this.$snotify.error("Please,First Login By Your Account !");
        return;
      }
      if (this.comment == "") {
        this.$snotify.error("Please Fill Comment Field !");
        return;
      }
      try {
        let config = {
          headers: {
            Authorization: `Bearer ${this.token}`,
          },
        };

        const { data } = await this.$axios.post(
          "/v1/comments",
          {
            event_id: this.eventId,
            title: this.titleInput,
            description: this.comment,
          },
          config
        );
        this.$snotify.success("Comment Successfully Added");
        this.comment = "";
      } catch (e) {
        if (e && e.response && e.response.status == 403) {
          this.$snotify.error("You don't have permission to coomment");
          return;
        }
        this.$snotify.error("Someting Is Wrong");
      }
    },
  },
  created() {
    this.titleInput = this.title;
  },
};
</script>

<style lang="scss">
.comment-container {
  margin-top: 25px;
  display: flex;
  min-height: 80px;
  flex-direction: column;
  justify-content: space-between;
  align-items: start;
  & .header {
    margin: 10px 0;
  }
  & .input-container {
    width: 100%;
    position: relative;
    overflow: hidden;
    & input.input {
      width: 35%;
    }
    & .input {
      width: 100%;
      // height: 30px;
      padding: 5px;
      margin-bottom: 10px;
    }
    & .message {
      position: absolute;
      width: 50%;
      left: 25%;
      top: -80;
      background-color: rgb(22, 17, 17);
      height: 30px;
      text-align: center;
      animation-name: slideIn;
      animation-duration: 2s;
      animation-timing-function: cubic-bezier(0, 1.13, 1, -0.04);
      border-radius: 5px;
      font-size: 14px;
      font-weight: 500;
      display: flex;
      justify-content: center;
      align-items: center;
      display: none;
    }
    & .display {
      display: flex;
    }
  }
  & .button {
    margin: 0 !important;
  }
}

@keyframes slideIn {
  0% {
    top: -80px;
  }
  100% {
    top: 70px;
  }
}
.button {
  pointer-events: auto;
  cursor: pointer;
  background: #e7e7e7;
  border: none;
  padding: 0.75rem 1.5rem;
  margin: 0;
  font-family: inherit;
  font-size: inherit;
  position: relative;
  display: inline-block;
}

.button::before,
.button::after {
  position: absolute;
  top: 0;
  left: 0;
  width: 100%;
  height: 100%;
}

.button--mimas {
  text-transform: uppercase;
  letter-spacing: 0.05rem;
  font-weight: 700;
  font-size: 0.7rem;
  border-radius: 0.1rem;
  overflow: hidden;
  color: #fff;
  background: #e7e7e7;
}

.button--mimas span {
  position: relative;
  mix-blend-mode: difference;
}

.button--mimas::before {
  content: "";
  background: #000;
  width: 120%;
  left: -10%;
  transform: skew(30deg);
  transition: transform 0.4s cubic-bezier(0.3, 1, 0.8, 1);
}

.button--mimas:hover::before {
  transform: translate3d(100%, 0, 0);
}
</style>