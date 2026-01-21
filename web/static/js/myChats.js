const AppComponent = {
  data() {
    return {
      loading: true,
      chats: [],
      loadingMess: true,
      messBox: {
        id: -1,
        username: "null",
        avatar: "",
        messages: [],
      },
      socket: null,
    };
  },

  mounted() {
    console.log("mounted");
    this.getchatList();
    // создаём веб сокет
    this.socket = new WebSocket("ws://localhost:8080/ws");

    this.socket.onmessage = this.getWSmessage;
  },

  watch: {
    "$route.params.iduser": {
      handler(newID) {
        if (newID) {
          this.getMessagesList(newID);
        }
      },
      immediate: true,
    },
  },

  computed: {
    sortedChats() {
      return [...this.chats.chats].sort(
        (a, b) => new Date(b.time) - new Date(a.time),
      );
    },
  },

  methods: {
    //   // Получение сообщения по WS
    async getWSmessage(event) {
      console.log("getWSmessage");
      try {
        let data = JSON.parse(event.data); // ПОЛУЧЕНИЕ по СОКЕТУ
        let type = data.type;
        let message = data.message;
        let chat = data.chat;
        if (type == 1) {
          // получение сообщения получателем
          for (let i = 0; i < this.chats.chats.length; i++) {
            if (this.chats.chats[i].id === message.id_sender) {
              this.chats.chats[i].last = message.text;
              this.chats.chats[i].time = message.time;
              this.chats.chats[i].me = message.me;
              break;
            }
          }
          if (this.messBox.id === message.id_sender) {
            let mess = Vue.reactive({
              text: message.text,
              me: false,
              await: false,
              time: message.time,
            });
            this.messBox.messages.push(mess);
            await Vue.nextTick();
            scrollDown();
          }
        } else if (type == 2) {
          // получение сообщения отправителем
          for (let i = 0; i < this.chats.chats.length; i++) {
            if (this.chats.chats[i].id === message.id_recipient) {
              this.chats.chats[i].last = message.text;
              this.chats.chats[i].time = message.time;
              this.chats.chats[i].me = message.me;
              break;
            }
          }
          await Vue.nextTick();
        } else if (type == 3) {
          // получение чата получателем
          this.chats.chats.push({
            id: chat.id_chat,
            username: chat.username,
            avatar: chat.avatar,
            time: "2025-06-15T20:14:35.1738221Z",
            last: "1",
          });
          console.log(this.chats.chats);
        } else if (type == 4) {
          // получение чата отправителем
          this.chats.chats.push({
            id: chat.id_chat,
            username: chat.username,
            avatar: chat.avatar,
            time: "2025-06-15T20:14:35.1738221Z",
            last: "1",
          });
          console.log(this.chats.chats);
        }
      } catch (e) {
        console.log("getWSmessage");
        alert(e);
      }
    },

    formatDate(timestamp) {
      const date = new Date(timestamp);
      const hours = String(date.getHours()).padStart(2, "0");
      const minutes = String(date.getMinutes()).padStart(2, "0");
      const day = String(date.getDate()).padStart(2, "0");
      const month = String(date.getMonth() + 1).padStart(2, "0");
      const year = date.getFullYear();

      return `${hours}:${minutes} ${day}.${month}.${year}`;
    },

    //загружаем сообщения
    async getchatList() {
      console.log("getchatList");
      try {
        const response = await fetch("/api/chats/list");
        if (!response.ok) {
          throw new Error(`HTTP error! status: ${response.status}`);
        }
        this.chats = await response.json();
        console.log(this.chats.chats);
        if (this.chats === null) this.chats.chats = [];
        this.loading = false;
      } catch (error) {
        console.log("getchatList");
        alert(error);
      }
    },

    // Изменение роутера и чата
    changeChat(event) {
      try {
        this.$router.push(
          `/chats/id${event.currentTarget.getAttribute("data-userChatID")}`,
        );
      } catch (error) {
        console.log("changeChat");
        alert(error);
      }
    },

    // //получеие сообщений для данного чата
    async getMessagesList(idChat) {
      console.log("getMessagesList");
      try {
        const response = await fetch(`/api/chats/${idChat}/messages`);
        if (!response.ok) {
          throw new Error(`HTTP error! status: ${response.status}`);
        }
        this.messBox = await response.json();
        console.log(this.messBox);
        if (this.messBox.messages === null) {
          this.messBox.messages = [];
        }
        console.log(this.messBox);
        this.loadingMess = false;
        await Vue.nextTick();
        scrollDown();
      } catch (error) {
        console.log("getMessagesList");
        alert(error);
      }
    },

    // отправка сообщения
    async sendMessage() {
      console.log("sendMessage");
      try {
        let text = document.getElementById("inputMessage").value;
        if (text !== "") {
          let message = Vue.reactive({
            text: text,
            me: true,
            await: true,
            time: new Date(),
          });
          this.messBox.messages.push(message);
          document.getElementById("inputMessage").value = "";
          let body = { message: message };
          const response = await fetch(
            `/api/chats/id${this.messBox.id}/message`,
            {
              method: "POST",
              headers: {
                "Content-Type": "application/json;charset=utf-8",
              },
              body: JSON.stringify(body),
            },
          );
          if (!response.ok) {
            throw new Error(`HTTP error! status: ${response.status}`);
          }
          message.await = false;
          await Vue.nextTick();
          scrollDown();
        }
      } catch (error) {
        console.log("sendMessage");
        alert(error);
      }
    },
  },
};

// Настройка маршрутов, чтобы менялся url при выборе чата
const routes = [
  { path: "/chats", component: AppComponent },
  { path: "/chats/:iduser", component: AppComponent },
];

// Создаем роутер.
const router = VueRouter.createRouter({
  history: VueRouter.createWebHistory(),
  routes,
});

// Создаем приложение и используем роутер
Vue.createApp(AppComponent).use(router).mount("#app");

// для полосы прокрутки.
function scrollDown() {
  const chatContainer = document.getElementById("chat-container");
  chatContainer.scrollTop = chatContainer.scrollHeight;
}
