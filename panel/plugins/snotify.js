// Place the following into its own module file for easy import.
import Vue from 'vue'
import Snotify, {SnotifyPosition} from 'vue-snotify'
import CKEditor from 'ckeditor4-vue';


const options = {
  toast: {
    position: SnotifyPosition.rightBottom
  }
}

Vue.use(Snotify, options)
Vue.use( CKEditor );
