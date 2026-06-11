<template>

  <div id='page'>

    <preload v-if="loading"></preload>

    <template v-else>
      <alert v-if="showAlert" :close="()=>showAlert = false" :done="deleteImage" type="delete"
             :title="$t('alerts')['delete']"></alert>

      <div class="mb-8"></div>
      <div class="search-add-box mb-5">
        <div></div>
        <!--<div class="search-box">
          <input type="text" :placeholder="$t('search')" v-model="search">
          <img src="~/assets/img/svg/search.svg">
        </div>-->

        <div>

          <div class="btn-box accent-bg mrl-3">
            <label for="imageInput">{{ $t('add') }}</label>
            <input hidden type="file" id="imageInput" ref="newImage" name="img" multiple
                   accept="file_extension|audio/*|video/*|image/*|media_type" v-on:change="addImage()"/>
          </div>


        </div>


      </div>

      <preload v-if="loading2"></preload>

      <template v-else></template>
      <section id='table' class="card">

        <div class='row'>
          <div class='item' v-for="(media,index) in medias" :key="index + 'gallery'">
            <div class="item-box">
              <a :href="makeMediaURL(media.paths.small)" target="_blank" class="image">
                <img :src="makeMediaURL(media.paths.small)">
              </a>
              <img class="delete" src="~/assets/img/trash.png" @click="showAlert=true; selectID = media.id ">
            </div>

            <div class="detail">
              <p class="name">{{ media.old_name }}</p>
              <p class="time"> {{ convertTime(media.created, $i18n.locale) }}</p>
            </div>

          </div>
        </div>

        <div class='table-footer'>
          <div class='buttons'>
            <svg @click="nextPage" width="7" height="10" viewBox="0 0 7 10" fill="none"
                 xmlns="http://www.w3.org/2000/svg">
              <path class="multi-stroke" d="M1.40527 9.25293L5.60527 4.95288L1.40527 0.75293" stroke-miterlimit="10"
                    stroke-linecap="round" stroke-linejoin="round"/>
            </svg>
            <svg @click="prePage" width="6" height="10" viewBox="0 0 6 10" fill="none"
                 xmlns="http://www.w3.org/2000/svg">
              <path class="multi-stroke" d="M5.19189 0.76123L0.991898 5.06128L5.19189 9.26123" stroke-miterlimit="10"
                    stroke-linecap="round" stroke-linejoin="round"/>
            </svg>
          </div>

          <div class='counter'>
            <span class='number'>{{ page }} </span>
            <span class='dash'> - </span>
            <span class='total'> {{ totalPage }}</span>
          </div>

          <div class='per-page'>
            <span>{{ $t("table")["countInPage"] }}</span>
            <div class='dropdown'>
              <svg width="7" height="4" viewBox="0 0 7 4" fill="none" xmlns="http://www.w3.org/2000/svg">
                <path class="multi-stroke" d="M1.05078 0.76123L3.55078 3.26123L6.05078 0.76123" stroke="#909090"
                      stroke-linecap="round" stroke-linejoin="round"/>
              </svg>

              <span>{{ count }}</span>

              <div class='menu card'>
                <div class='option' @click="count=30">30</div>
                <div class='option' @click="count=50">50</div>
                <div class='option' @click="count=100">100</div>
              </div>

            </div>
          </div>
        </div>

      </section>
    </template>


  </div>

</template>

<script>

import preload from '~/components/Preload.vue'
import alert from "~/components/Alert";


export default {

  components: {
    preload,
    alert,
    showAlert: false,
  },

  data() {
    return {
      loading: true,
      loading2: false,
      count: 30,
      page: 1,
      total: 0,
      totalPage: 0,
      selected: [],
      medias: [],
      selectID: "",
      sort: "-created",

      showAlert: false,
    }
  },


  methods: {
    getData: async function () {
      this.selectID = "";
      this.loading2 = true;
      try {
        const {data} = await this.$axios.get('/v1/medias', {
          params: {
            page: this.page,
            limit: this.count,
            sort: this.sort
          },
          headers: {Authorization: `Bearer ${this.$store.state.user.token}`}
        });
        this.medias = data.medias;
        this.total = data.total_count;
        this.totalPage = Math.ceil(this.total / this.count);

      } catch (error) {

      }
      this.loading = false;
      this.loading2 = false;
    },
    deleteImage: async function () {
      this.loading2 = true;
      try {
        const {data} = await this.$axios.delete('/v1/medias/' + this.selectID, {
          headers: {Authorization: `Bearer ${this.$store.state.user.token}`},
        });
        this.getData();
        this.$snotify.success(this.$t("alerts")["success"]);
      } catch (error) {
        this.$snotify.error(this.$t("alerts")["error"]);
        console.log(error);
      }
      this.loading2 = false;
      this.showAlert = false;
    },
    addImage: async function () {
      this.loading2 = true;
      try {
        for (let item of this.$refs.newImage.files) {
          const formData = new FormData();
          formData.append('file', item);

          const {data} = await this.$axios.post('/v1/medias', formData, {
            headers: {
              Authorization: `Bearer ${this.$store.state.user.token}`,
              'Content-Type': 'multipart/form-data'
            },
          });
        }
        this.$snotify.success(this.$t("alerts")["success"]);
        this.getData();
      } catch (error) {
        this.$snotify.error(this.$t("alerts")["error"]);
        console.log(error);
      }

      this.loading2 = false;
    },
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
    }
  },
  watch: {
    count: function () {
      this.page = 1;
      this.getData();
    },

  },

  mounted() {
    this.getData();
  }


}
</script>

<style lang="scss" scoped>

@import "assets/style/style";


.search-add-box {
  display: flex;
  justify-content: space-between;
}

.search-box {
  width: 350px;
  height: 40px;
  background: white;
  border: 1px solid #E0E0E0;
  border-radius: 5px;
  position: relative;

  input {
    width: 100%;
    height: 100%;
    border: none;
    padding: 1px 5px;
  }

  img {
    position: absolute;
    top: 50%;
    left: 5px;
    transform: translateY(-50%);
  }

}

.en .search-box img {
  right: 5px;
  left: auto;
}

.btn-box {
  display: inline-block;
  width: 150px;
  height: 40px;
  color: white;
  border-radius: 5px;
  text-align: center;
  cursor: pointer;
  position: relative;

  a {
    color: white;
    text-align: center;
  }

  label {
    padding-top: 10px;
    cursor: pointer;
    display: inline-block;
    height: 100%;
    width: 100%;
  }
}


#table {
  .row {
    display: flex;
    flex-wrap: wrap;

    padding: 10px;
    font-size: $font-size + 2;
    color: var(--color-text-table);
    align-items: flex-start;

    .item {
      width: 20%;
      padding: 10px;
      position: relative;

      &:hover {
        .item-box .delete {
          opacity: 1;
        }
      }
    }

    .item-box {

      margin: auto;

      .delete {
        opacity: 0;
        position: absolute;
        bottom: 25px;
        left: 10px;
        height: 25px;
        transition: .3s;
        cursor: pointer;
      }
    }


    .detail {
      display: flex;
      flex-direction: column;
      justify-content: space-between;
      align-items: center;


      p {
        text-align: center;
        margin: 0 0 10px 0;
      }

      .name {
        direction: ltr;
        word-wrap: break-word;
        width: 100%;
        overflow: hidden;
        font-size: $font-size + 5;
        color: var(--color-text-primary);
      }
    }

    .image {
      width: 100%;
      margin: auto;
      overflow: hidden;

      img {
        width: 100%;
        max-height: 250px;
        border-radius: 2px;
      }
    }
  }

  .table-footer {
    padding: 20px 30px;
    display: flex;
    align-items: center;
    font-size: $font-size - 1;
    color: var(--color-text-table);

    .buttons {
      width: 30px;
      display: flex;
      justify-content: space-between;
      direction: rtl;
      cursor: pointer;

      .multi-stroke {
        stroke: var(--color-text-primary);
      }

      svg:hover .multi-stroke {
        stroke: var(--color-primary);
      }
    }

    .counter {
      margin: 0px 15px;
    }

    .per-page {
      display: flex;
      align-items: center;
      font-weight: 300;

      .dropdown {
        margin: 0px 8px;
        border-bottom: 1px solid var(--color-text-table);
        position: relative;
        cursor: pointer;
        width: 30px;
        text-align: center;

        &:hover {
          svg {
            transform: rotate(-180deg);
          }

          .menu {
            max-height: 200px;
          }

        }
      }

      .menu {
        position: absolute;
        background-color: var(--color-header-bg);

        width: 100%;
        border-radius: 0px 0px 6px 6px;
        color: var(--color-text-table);
        max-height: 0px;
        overflow: hidden;

        .option {
          text-align: center;
          padding: 5px 0px;
          border-top: 1px solid var(--color-table-border);
          cursor: pointer;
        }

      }
    }


  }


}


</style>
