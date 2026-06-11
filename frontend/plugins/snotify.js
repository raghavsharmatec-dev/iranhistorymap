// Place the following into its own module file for easy import.
import Vue from 'vue'
import Snotify, { SnotifyPosition } from 'vue-snotify'
import VueTippy, { TippyComponent } from "vue-tippy";
import "tippy.js/themes/light.css";
import "tippy.js/themes/light-border.css";
import "tippy.js/themes/google.css";
import "tippy.js/themes/translucent.css";

Vue.use(VueTippy, {
    directive: "tippy", // => v-tippy
    flipDuration: 1000,
    popperOptions: {
        modifiers: {
            preventOverflow: {
                enabled: true
            }
        }
    }
});
Vue.component("tippy", TippyComponent);

const options = {
    toast: {
        position: SnotifyPosition.rightBottom
    }
}

Vue.use(Snotify, options);
let pos = { top: 0, left: 0, x: 0, y: 0 };
pos = {
    // The current scroll 
    left: 0,
    top: 0,
    // Get the current mouse position
    x: 0,
    y: 0,
};

var board = document.body.querySelector('#board');
document.addEventListener("mousedown", (e) => {
    if (e.target.classList.contains("ovx") || e.target.parentElement.classList.contains("ovx")) {
        return;
    }
    let board = document.body.querySelector('#board');
    document.body.style.cursor = "grab";
    pos = {
        // The current scroll 
        left: board.scrollLeft,
        top: board.scrollTop,
        // Get the current mouse position
        x: e.clientX,
        y: e.clientY,
    };
    document.addEventListener("mousemove", mouseMoveHandler, true)
});

function mouseMoveHandler(e) {
    let board = document.body.querySelector('#board');
    document.body.style.cursor = "grab";
    const dx = e.clientX - pos.x;
    board.scrollLeft = pos.left - dx;
}
document.addEventListener("mouseup", () => {
    document.body.style.cursor = "auto";
    document.removeEventListener("mousemove", mouseMoveHandler, true);
});