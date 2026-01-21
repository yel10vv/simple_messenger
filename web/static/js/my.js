async function signUser() {
  let username = document.getElementById("loginInput").value;
  let password = document.getElementById("floatingPassword").value;
  let user = {
    username: username,
    password: password,
  };
  let url = `/api/sign`;
  let response = await fetch(url, {
    method: "POST",
    headers: {
      "Content-Type": "application/json;charset=utf-8",
    },
    body: JSON.stringify(user),
  });
  if (!response.ok) {
    if (response.status == 401) {
      alert("Введены некорретные данные");
    } else {
      alert("Возникла ошбка. проверьте данные и попробуйте позже");
    }
  } else {
    url = `/profile`;
    window.location.href = url;
  }
}

async function registerUser() {
  let username = document.getElementById("loginInput").value;
  let email = document.getElementById("emailInput").value;
  let password = document.getElementById("floatingPassword").value;
  let user = {
    username: username,
    email: email,
    password: password,
  };
  let url = `/api/registration`;
  let response = await fetch(url, {
    method: "POST",
    headers: {
      "Content-Type": "application/json;charset=utf-8",
    },
    body: JSON.stringify(user),
  });
  if (!response.ok) {
    if (response.status == 400) {
      alert("Введены некорретные данные");
    } else if (!response.status == 409) {
      alert("Логин или почта уже заняты");
    } else {
      alert("Возникла ошбка. проверьте данные и попробуйте позже");
    }
  } else {
    url = `/profile`;
    window.location.href = url;
  }
}

async function changeUsername() {
  let username = document.getElementById("inputUsername").value;
  let user = {
    username: username,
  };
  let url = `/api/profile/username`;
  let response = await fetch(url, {
    method: "PUT",
    headers: {
      "Content-Type": "application/json;charset=utf-8",
    },
    body: JSON.stringify(user),
  });
  if (response.ok) {
    let data = await response.json();
    let username = data.user.username;
    document.getElementById("outputUsername").innerText = username;
  } else {
    alert("Не подходящий логин");
  }
}

async function changeEmail() {
  try {
    let email = document.getElementById("inputEmail").value;
    let user = {
      email: email,
    };
    let url = `/api/profile/email`;
    let response = await fetch(url, {
      method: "PUT",
      headers: {
        "Content-Type": "application/json;charset=utf-8",
      },
      body: JSON.stringify(user),
    });
    if (response.ok) {
    } else {
      alert("Не подходящий email");
    }
  } catch (e) {
    alert(e);
  }
}

async function changePass() {
  try {
    let password = document.getElementById("newPassword").value;
    let user = {
      password: password,
    };
    let url = `/api/profile/password`;
    let response = await fetch(url, {
      method: "PUT",
      headers: {
        "Content-Type": "application/json;charset=utf-8",
      },
      body: JSON.stringify(user),
    });
    if (response.ok) {
    } else {
      alert("Не подходящий password");
    }
  } catch (e) {
    alert(e);
  }
}

async function deleteUser() {
  try {
    let url = `/api/profile`;
    let response = await fetch(url, {
      method: "DELETE",
    });
    if (!response.ok) {
      alert("Ошибка при удаление");
    } else {
      window.location.href = "/sign";
    }
  } catch (e) {
    alert(e);
  }
}

async function uploadImage(e) {
  try {
    const [file] = e.target.files;
    const formData = new FormData();
    formData.append("image", file);
    let response = await fetch("/api/image", {
      method: "POST",
      body: formData,
    });
    if (!response.ok) {
      alert("Error");
    } else {
      let data = await response.json();
      let image = data.user.image;
      document.getElementById("avatar").src = image;
      // document.getElementById('avatar').onload = () => fetch("/api/image/"+image, {
      //     method: 'GET',
      // });
      // document.getElementById('avatar').src
    }
    // const imageURL = URL.createObjectURL(file);
    // document.getElementById('avatar').src = imageURL;
    // e.target.value = null;
    // document.getElementById('avatar').onload = () => URL.revokeObjectURL(imageURL);
  } catch (e) {
    alert("catch: " + e);
  }
}

async function searchUser(event) {
  try {
    if (event.key === "Enter") {
      let username = document.getElementById("searchUser").value;
      // alert(`/profile/${username}`);
      window.location.href = `/profile/${username}`;
      //alert(window.location);
    }
  } catch (e) {
    alert(e);
  }
}

if (document.getElementById("registerUser") !== null)
  document
    .getElementById("registerUser")
    .addEventListener("click", registerUser);
if (document.getElementById("signUser") !== null)
  document.getElementById("signUser").addEventListener("click", signUser);
if (
  document.getElementById("inputUsername") !== null &&
  document.getElementById("inputUsernameBtn") !== null
)
  document
    .getElementById("inputUsernameBtn")
    .addEventListener("click", changeUsername);
if (
  document.getElementById("inputEmail") !== null &&
  document.getElementById("inputEmailBtn") !== null
)
  document
    .getElementById("inputEmailBtn")
    .addEventListener("click", changeEmail);
if (
  document.getElementById("newPassword") !== null &&
  document.getElementById("newPasswordBtn") !== null
)
  document
    .getElementById("newPasswordBtn")
    .addEventListener("click", changePass);
if (document.getElementById("deleteProfile") !== null)
  document
    .getElementById("deleteProfile")
    .addEventListener("click", deleteUser);
if (document.getElementById("myfile") !== null)
  document.getElementById("myfile").addEventListener("change", uploadImage);
if (document.getElementById("searchUser") !== null)
  document.getElementById("searchUser").addEventListener("keydown", searchUser);
