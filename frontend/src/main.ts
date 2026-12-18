import { createApp } from "vue";
import { createPinia } from "pinia";
import Antd from "ant-design-vue";
import { registerConsoleUI } from "./ui";
import "ant-design-vue/dist/reset.css";
import "tdesign-vue-next/es/style/index.css";
import App from "./App.vue";
import router from "./router";
import "./styles/theme.css";
import "./styles/admin.css";
import "./styles/tdesign.css";

const app = createApp(App);
app.use(createPinia());
app.use(router);
app.use(Antd);
registerConsoleUI(app);
app.config.globalProperties.$t = () => "";
app.mount("#app");
