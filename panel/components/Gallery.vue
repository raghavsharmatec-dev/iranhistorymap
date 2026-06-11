<template>

  <div id="media">
    <div id="gallery" :class="[gallery]">

      <div class='popup'>

        <div class='header'>
          <div class='title'>{{ $t('public')['galleryTitle'] }}</div>
          <div class='close-btn' @click="gallery = 'close'"><img src="~/assets/img/svg/close.svg"></div>
        </div>

        <preload v-if="loading"></preload>


        <div class='gallery' v-else>
          <div class='image' v-for="(image,index) in medias" :class="{active:picturesId.includes(image.id)}"
               @click="addPicture(image)">
            <img :src="getBaseURL() + image.paths.large">
          </div>
        </div>

        <div class="footer">

          <div class='page-btn mrl-5'>
            <svg @click="nextPage()" width="7" height="10" viewBox="0 0 7 10" fill="none"
                 xmlns="http://www.w3.org/2000/svg">
              <path class="multi-stroke" d="M1.40527 9.25293L5.60527 4.95288L1.40527 0.75293" stroke-miterlimit="10"
                    stroke-linecap="round" stroke-linejoin="round"/>
            </svg>

            <div class='counter'>{{ thisPage }} / {{ lastPage }}</div>
            <svg @click="prevPage()" width="6" height="10" viewBox="0 0 6 10" fill="none"
                 xmlns="http://www.w3.org/2000/svg">
              <path class="multi-stroke" d="M5.19189 0.76123L0.991898 5.06128L5.19189 9.26123" stroke-miterlimit="10"
                    stroke-linecap="round" stroke-linejoin="round"/>
            </svg>

          </div>
          <div class='buttons'>

            <button-component :text="$t('public')['submit']" type="auth" :preload='btnLoading'
                              @click.native="apply();gallery = 'close';"></button-component>
            <div class='input'>
              <button-component :text="$t('public')['upload']" type="white"></button-component>
              <input type="file" id="imageInput" ref="picture" name="img" accept="image/*" v-on:change="uploadMedia()"/>
            </div>
          </div>

        </div>

      </div>

    </div>

    <div class='input-box'>

      <div class='image-input'>
        <div class='images' v-if="pictures.length && !isUrl">

          <div class='image' v-for="(picture,index) in pictures">
            <img :src="getBaseURL() + picture.paths.large">
            <div class='hover-box'>
              <div class="view" @click="viewPicture(picture)"><img src="~/assets/img/svg/eye.svg" ></div>
              <div class="delete" @click="removePicture(picture)"><img src="~/assets/img/svg/close.svg" ></div>
            </div>
          </div>

        </div>
        <div class='images' v-if=" isUrl && pictureUrl">
          <div class='image'>
            <img :src="getBaseURL() + pictureUrl">
            <div class='hover-box'>
              <div class="view" @click="viewPicture(pictureUrl)"><img src="~/assets/img/svg/eye.svg" ></div>
              <div class="delete" @click="removePicture(pictureUrl)"><img src="~/assets/img/svg/close.svg" ></div>
            </div>
          </div>

        </div>

        <div class='img-input'>
          <button-component :text="$t('public')['addPic']" type="auth"
                            @click.native="gallery = 'open'"></button-component>
        </div>

      </div>
    </div>

    <div class='view-picture-box' :class="viewPicturePopup" v-if="viewPicturePopup == 'open'">
        <img :src="viewPictureUrl">
        <div class="close-btn" @click="viewPicturePopup = 'close'"><img src="~/assets/img/svg/delete.svg"></div>
    </div>

  </div>

</template>


<script>

import preload from '~/components/Preload.vue'
import buttonComponent from '~/components/Button.vue'

export default {

  components: {
    'preload': preload,
    'button-component': buttonComponent,


  },

  data() {
    return {
      loading: false,
      btnLoading: false,

      medias: '',

      pictures: [],
      picturesId: [],
      pictureUrl : "",

      gallery: 'close',
      viewPicturePopup:'close',
      viewPictureUrl:'',

      temp: [],

      thisPage: 1,
      lastPage: '',
      total: '',


    }
  },

  props: {
    submit: {
      type: Function,
    },
    type: {
      type: String,
      default: 'multiple',
    },
    picturesIdProp: {},
    isUrl: false,
  },

  methods: {

    buildGallery: async function () {
      this.loading = true;


      try {
        let config = {headers: {Authorization: `Bearer ${this.$store.state.user.token}`}};

        const response = await this.$axios.get('/v1/medias', {
          params: {
            page: this.thisPage,
            limit: 24,
          },
          headers: {Authorization: `Bearer ${this.$store.state.user.token}`}
        });
        this.medias = response.data.medias;
        this.total = response.data.total_count;
        this.lastPage = parseInt(response.data.total_count / 24) + 1;
      } catch (e) {
        this.$snotify.error(this.$t("alerts")["error"]);
      }


      this.loading = false;
    },

    nextPage() {
      if (this.thisPage !== this.lastPage) {
        this.thisPage += 1;
        this.buildGallery();
      }
    },

    prevPage() {
      if (this.thisPage !== 1) {
        this.thisPage -= 1;
        this.buildGallery();
      }
    },

    addPicture(image) {

      if (this.isUrl){
        this.pictureUrl = image.paths.large
        this.temp.push(image);
        this.picturesId.push(image.id)
      }else {
        if (this.type == 'single' && this.picturesId.length == 1 && !this.picturesId.includes(image.id)) {

        } else {
          Array.prototype.remove = function () {
            var what, a = arguments, L = a.length, ax;
            while (L && this.length) {
              what = a[--L];
              while ((ax = this.indexOf(what)) !== -1) {
                this.splice(ax, 1);
              }
            }
            return this;
          };

          // delete

          if (this.picturesId.includes(image.id)) {
            this.removePicture(image);
          } else {
            this.temp.push(image);
            this.picturesId.push(image.id)
          }
        }
      }

    },

    removePicture(picture) {
      Array.prototype.remove = function () {
        var what, a = arguments, L = a.length, ax;
        while (L && this.length) {
          what = a[--L];
          while ((ax = this.indexOf(what)) !== -1) {
            this.splice(ax, 1);
          }
        }
        return this;
      };


      if (this.isUrl){
          this.pictureUrl = ""
      }
      else{
        this.pictures.remove(picture);
        this.temp.remove(picture);
        this.picturesId.remove(picture.id);
      }
      this.apply();
    },

    apply() {

      if (this.isUrl){
        this.picturesId = [];
        this.submit(this.pictureUrl);
      }
      else{
        const pictures = this.temp;
        this.pictures = [];
        for (let i = 0; i < this.temp.length; i++) {
          this.pictures.push(this.temp[i]);
        }
        this.submit(this.picturesId);
      }
    },

    uploadMedia: async function () {
      const formdata = new FormData();
      let config = {headers: {Authorization: `Bearer ${this.$store.state.user.token}`}};
      formdata.append('file', this.$refs.picture.files[0]);
      this.loading = true;
      const response = await this.$axios.$post("/v1/medias", formdata, config);
      this.buildGallery();
      this.loading = false
    },

    viewPicture(picture){
      this.viewPicturePopup = 'open';
      if (this.isUrl){
        this.viewPictureUrl = this.getBaseURL() + this.pictureUrl;
      }
      else {
        this.viewPictureUrl = this.getBaseURL() + picture.paths.large;
      }
    }


  },

  mounted: async function () {

    if (this.isUrl){
      this.pictureUrl = this.picturesIdProp;
    }
    else{
      if (this.picturesIdProp) {

        if (this.picturesIdProp.length === 1 && this.picturesIdProp[0] === '') {
          this.picturesId = []
        } else if (typeof this.picturesIdProp === "object") {
          this.picturesId = this.picturesIdProp;
        } else {
          this.picturesId = [this.picturesIdProp];
        }

        let config = {headers: {Authorization: `Bearer ${this.$store.state.user.token}`}};


        if (this.picturesId.length) {
          for (let i = 0; i < this.picturesId.length; i++) {
            if (this.picturesId[i].length) {
              try {
                const mediaRes = await this.$axios.$get("/v1/medias/" + this.picturesId[i], config);
                this.pictures.push(mediaRes.media)
              } catch (e) {
                this.$snotify.error(this.$t("alerts")["error"]);
                this.$snotify.error(e.response.data.error);
                this.picturesId = []
              }

            }

          }
        }

      }
    }

    this.buildGallery();
  }
}

</script>

<style lang="scss" scoped>

@import "assets/style/_style";


#media {
  flex-grow: 1;
  flex-wrap: wrap;
  max-width: 300px;
  display: flex;
  align-items: center;
}

#gallery {
  position: fixed;
  top: 0;
  left: 0;
  width: 100%;
  height: 100%;
  z-index: 800;
  background-color: rgba(0, 0, 0, 0.5);
  display: flex;
  align-items: center;
  justify-content: center;


  &.close {
    display: none;

  }

  &.open {
    opacity: 1;
  }

}

#preload {
  height: 550px;
}

.popup {
  width: 800px;
  height: 700px;
  background-color: var(--color-main-bg);
  border-radius: 4px;
  padding: 20px 25px;

  .header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    color: var(--color-text-primary);

    .close-btn {
      color: #EB5757;
      font-size: 30px;
      cursor: pointer;
    }
  }

  .gallery {
    width: 100%;
    min-height: 550px;
    max-height: 550px;
    display: flex;
    justify-content: space-around;
    flex-wrap: wrap;
    overflow: hidden;
    cursor: pointer;


    .image {
      width: 110px;
      height: 110px;
      margin-bottom: 20px;
      background-color: rgba(0, 0, 0, 0.15);
      position: relative;

      img {
        width: 100%;
        height: 100%;
        object-fit: cover;
      }

      &.active {
        &::after {
          content: '';
          width: 15px !important;
          height: 25px !important;
          display: inline-block;
          transform: rotate(45deg);
          position: absolute;
          height: var(--height);
          width: var(--width);
          border-bottom: 4px solid var(--color-primary);
          border-right: 4px solid var(--color-primary);
          right: -10px;
          top: 0px;
          z-index: 800;
        }
      }
    }
  }

  .footer {
    display: flex;
    justify-content: space-between;
    align-items: center;

    .page-btn {
      display: flex;
      justify-content: space-between;
      align-items: center;
      color: var(--color-text-primary);
      width: 50px;

      svg {
        cursor: pointer;


        &:hover .multi-stroke {
          stroke: var(--color-primary);
        }
      }
    }
  }


  .buttons {
    padding-top: 10px;

    .input {
      position: relative;

      input {
        position: absolute;
        top: 0px;
        z-index: 800;
        height: 100%;
        opacity: 0;
      }
    }
  }
}

  .view-picture-box{
    position: fixed;
    top: 0;
    right: 0;
    width: 100%;
    height: 100%;
    z-index: 999;
    background-color: rgba(0,0,0,0.7);
    display: flex;
    align-items: center;
    justify-content: center;

    .close-btn{
      width: 30px;
      height: 30px;
      position: absolute;
      top: 10px;
      right: 10px;
      cursor: pointer;

      img{
        width: 100%;
        height: 100%;
      }
    }

    img{
      width: 50%;
    }
  }


</style>
