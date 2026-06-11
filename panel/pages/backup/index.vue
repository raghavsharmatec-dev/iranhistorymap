<template>

  <div id='list-page'>

    <preload v-if="loading"></preload>
    <template v-else>

      <section id='table' class="card">
        <p class="primary-text download">
          {{ $t("backupText") }}
        </p>
        <button class="success-bg" @click="backup">
          {{ $t("download") }}
        </button>

      </section>
    </template>


  </div>

</template>

<script>

import preload from '~/components/Preload.vue'
import Button from "@/components/Button";

export default {

  components: {
    Button,
    preload,
  },

  data() {
    return {
      loading: false,
    }
  },


  methods: {
    backup: async function () {
      try {
        let config = {headers: {Authorization: `Bearer ${this.$store.state.user.token}`}, responseType: 'arraybuffer'};
        const response = await this.$axios.get('/v1/backups', config);


        const downloadUrl = window.URL.createObjectURL(new Blob([response.data]));
        const link = document.createElement('a');
        link.href = downloadUrl;
        link.setAttribute('download', 'file.gz'); //any other extension
        document.body.appendChild(link);
        link.click();
        link.remove();

      } catch (e) {
        this.$snotify.error(this.$t("alerts")["error"]);
        this.$snotify.error(e.response.data.error);
      }
    },
  },


}
</script>

<style lang="scss" scoped>
.download {
  padding: 25px 10px 0 10px;
}

button {
  color: white;
  border: none;
  padding: 5px 15px;
  border-radius: 5px;
  margin: 0 0 15px 10px;
  cursor: pointer;
}
</style>
