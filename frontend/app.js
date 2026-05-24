const apiBase = `${window.location.origin}/api`;
const authView = document.querySelector("#auth-view");
const appView = document.querySelector("#app-view");
const clientView = document.querySelector("#client-view");
const toast = document.querySelector("#toast");
const authForm = document.querySelector("#auth-form");
const authOutput = document.querySelector("#auth-output");
const authTitle = document.querySelector("#auth-title");
const authSubmit = document.querySelector("#auth-submit");
const loginTab = document.querySelector("#login-tab");
const registerTab = document.querySelector("#register-tab");
const restaurantsList = document.querySelector("#restaurants-list");
const menuList = document.querySelector("#menu-list");
const ordersList = document.querySelector("#orders-list");
const menuRestaurantSelect = document.querySelector("#menu-restaurant-select");
const orderMenuSelect = document.querySelector("#order-menu-select");
const statusOrderSelect = document.querySelector("#status-order-select");
const clientMenuSelect = document.querySelector("#client-menu-select");
const clientMenuList = document.querySelector("#client-menu-list");
const clientRestaurantsList = document.querySelector("#client-restaurants-list");
const clientOrderForm = document.querySelector("#client-order-form");

let token = localStorage.getItem("food_delivery_token") || "";
let authMode = "login";
const state = {
  restaurants: [],
  menuItems: [],
  orders: [],
  lastUpdated: null,
  profile: null,
};

function escapeHTML(value) {
  return String(value ?? "")
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;")
    .replaceAll("'", "&#039;");
}

function showToast(message, isError = false) {
  toast.textContent = message;
  toast.classList.toggle("error", isError);
  toast.hidden = false;
  window.clearTimeout(showToast.timer);
  showToast.timer = window.setTimeout(() => {
    toast.hidden = true;
  }, 3200);
}

async function api(path, options = {}) {
  const headers = {
    "Content-Type": "application/json",
    ...(options.headers || {}),
  };

  if (token && options.auth !== false) {
    headers.Authorization = `Bearer ${token}`;
  }

  const response = await fetch(`${apiBase}${path}`, {
    ...options,
    headers,
  });
  const text = await response.text();
  let data = null;

  if (text) {
    try {
      data = JSON.parse(text);
    } catch (error) {
      data = text;
    }
  }

  if (!response.ok) {
    const message = typeof data === "object" ? data?.error : data;
    throw new Error(message || response.statusText);
  }

  return data;
}

function formData(form) {
  return Object.fromEntries(new FormData(form).entries());
}

function setText(selector, value) {
  const target = document.querySelector(selector);
  if (target) {
    target.textContent = value;
  }
}

function formatMoney(value) {
  const amount = Number(value) || 0;
  const hasCents = Math.round(amount) !== amount;
  return amount.toLocaleString("en-US", {
    style: "currency",
    currency: "USD",
    minimumFractionDigits: hasCents ? 2 : 0,
    maximumFractionDigits: 2,
  });
}

function formatDate(value) {
  if (!value) {
    return "New";
  }

  const date = new Date(value);
  if (Number.isNaN(date.getTime())) {
    return "New";
  }

  return date.toLocaleDateString("en-US", {
    month: "short",
    day: "numeric",
  });
}

function formatTime(value) {
  if (!value) {
    return "Never";
  }

  return value.toLocaleTimeString("en-US", {
    hour: "2-digit",
    minute: "2-digit",
  });
}

function statusClass(status) {
  return String(status || "created").toLowerCase().replace(/[^a-z0-9-]/g, "") || "created";
}

function getRestaurant(id) {
  return state.restaurants.find((restaurant) => Number(restaurant.id) === Number(id));
}

function getMenuItem(id) {
  return state.menuItems.find((item) => Number(item.id) === Number(id));
}

function renderSelect(select, rows, placeholder, labelFactory) {
  if (!select) {
    return;
  }

  const previousValue = select.value;
  const options = rows.map((row) => `
    <option value="${escapeHTML(row.id)}">${escapeHTML(labelFactory(row))}</option>
  `);

  select.innerHTML = `<option value="">${escapeHTML(placeholder)}</option>${options.join("")}`;

  if (rows.some((row) => String(row.id) === previousValue)) {
    select.value = previousValue;
  }
}

function renderChoices() {
  renderSelect(
    menuRestaurantSelect,
    state.restaurants,
    "Restaurant",
    (restaurant) => `#${restaurant.id} ${restaurant.name}`,
  );
  renderSelect(
    orderMenuSelect,
    state.menuItems,
    "Menu item",
    (item) => `#${item.id} ${item.name} (${formatMoney(item.price)})`,
  );
  renderSelect(
    statusOrderSelect,
    state.orders,
    "Order",
    (order) => `#${order.id} ${order.user_name} - ${order.status || "created"}`,
  );
  renderSelect(
    clientMenuSelect,
    state.menuItems,
    "Menu item",
    (item) => `#${item.id} ${item.name} (${formatMoney(item.price)})`,
  );
}

function markUpdated() {
  state.lastUpdated = new Date();
  setText("#last-updated", formatTime(state.lastUpdated));
}

function renderDashboard() {
  const activeOrders = state.orders.filter((order) => {
    const status = statusClass(order.status);
    return status !== "completed" && status !== "cancelled";
  }).length;

  setText("#restaurants-count", state.restaurants.length);
  setText("#menu-count", state.menuItems.length);
  setText("#orders-count", state.orders.length);
  setText("#active-orders-count", activeOrders);
  setText("#sidebar-restaurants-count", state.restaurants.length);
  setText("#sidebar-menu-count", state.menuItems.length);
  setText("#sidebar-orders-count", state.orders.length);
  setText("#last-updated", formatTime(state.lastUpdated));
}

function setAuthMode(mode) {
  authMode = mode;
  const isLogin = mode === "login";
  authTitle.textContent = isLogin ? "Sign in" : "Create account";
  authSubmit.textContent = isLogin ? "Login" : "Register";
  loginTab.classList.toggle("active", isLogin);
  registerTab.classList.toggle("active", !isLogin);
  authOutput.textContent = "";
}

function showAuth(message = "") {
  appView.hidden = true;
  clientView.hidden = true;
  authView.hidden = false;
  authOutput.textContent = message;
}

function showApp(profile) {
  state.profile = profile;
  authView.hidden = true;
  const isAdmin = profile?.role === "admin";
  appView.hidden = !isAdmin;
  clientView.hidden = isAdmin;

  const sessionText = profile?.username
    ? `Signed in as ${profile.username} (${profile.role || "client"})`
    : "Signed in";

  document.querySelector("#session-user").textContent = sessionText;
  document.querySelector("#client-session-user").textContent = sessionText;
}

function renderList(target, rows, emptyText, renderer) {
  target.innerHTML = "";
  if (!rows || rows.length === 0) {
    target.innerHTML = `<div class="empty-state">${escapeHTML(emptyText)}</div>`;
    return;
  }

  target.innerHTML = rows.map(renderer).join("");
}

async function checkHealth() {
  const status = document.querySelector("#api-status");
  try {
    await api("/health", { auth: false });
    status.textContent = "api online";
    status.classList.remove("offline");
  } catch (error) {
    status.textContent = "api offline";
    status.classList.add("offline");
  }
}

async function checkNotificationHealth() {
  const target = document.querySelector("#notification-status");
  try {
    await api("/notifications/health", { auth: false });
    target.textContent = "online";
    target.classList.remove("offline");
  } catch (error) {
    target.textContent = "offline";
    target.classList.add("offline");
  }
}

function renderRestaurants() {
  renderList(
    restaurantsList,
    state.restaurants,
    "No restaurants yet",
    (restaurant) => {
      const menuCount = state.menuItems.filter((item) => (
        Number(item.restaurant_id) === Number(restaurant.id)
      )).length;

      return `
      <article class="item">
        <div class="item-main">
          <strong>#${escapeHTML(restaurant.id)} ${escapeHTML(restaurant.name)}</strong>
          <div class="item-detail">
            <span>${escapeHTML(restaurant.address)}</span>
            <span>${escapeHTML(restaurant.phone || "No phone")}</span>
            <span>${menuCount} dish${menuCount === 1 ? "" : "es"}</span>
          </div>
        </div>
        <span class="badge created">${escapeHTML(formatDate(restaurant.created_at))}</span>
      </article>
    `;
    },
  );
}

function renderMenu() {
  renderList(
    menuList,
    state.menuItems,
    "No menu items yet",
    (item) => {
      const restaurant = getRestaurant(item.restaurant_id);
      return `
      <article class="item">
        <div class="item-main">
          <strong>#${escapeHTML(item.id)} ${escapeHTML(item.name)}</strong>
          <div class="item-detail">
            <span>${escapeHTML(restaurant?.name || `Restaurant #${item.restaurant_id}`)}</span>
            <span>Added ${escapeHTML(formatDate(item.created_at))}</span>
          </div>
        </div>
        <span class="badge">${escapeHTML(formatMoney(item.price))}</span>
      </article>
    `;
    },
  );
}

function renderOrders() {
  renderList(
    ordersList,
    state.orders,
    "No orders yet",
    (order) => {
      const status = order.status || "created";
      const className = statusClass(status);
      const itemPills = (order.items || []).map((orderItem) => {
        const menuItem = getMenuItem(orderItem.menu_item_id);
        const name = menuItem?.name || `Menu item #${orderItem.menu_item_id}`;
        return `
          <span class="order-pill">${escapeHTML(orderItem.quantity)} x ${escapeHTML(name)}</span>
        `;
      }).join("") || "<span class=\"order-pill\">No items</span>";

      return `
        <article class="item order-item status-${escapeHTML(className)}">
          <div class="item-main">
            <strong>#${escapeHTML(order.id)} ${escapeHTML(order.user_name)}</strong>
            <div class="item-detail">
              <span>${(order.items || []).length} line${(order.items || []).length === 1 ? "" : "s"}</span>
              <span>Created ${escapeHTML(formatDate(order.created_at))}</span>
            </div>
          </div>
          <span class="badge ${escapeHTML(className)}">${escapeHTML(status)}</span>
          <div class="order-items">${itemPills}</div>
        </article>
      `;
    },
  );
}

function renderWorkspace() {
  renderChoices();
  renderDashboard();
  renderRestaurants();
  renderMenu();
  renderOrders();
}

function renderClientRestaurants() {
  renderList(
    clientRestaurantsList,
    state.restaurants,
    "No restaurants available yet",
    (restaurant) => {
      const menuCount = state.menuItems.filter((item) => (
        Number(item.restaurant_id) === Number(restaurant.id)
      )).length;

      return `
        <article class="item">
          <div class="item-main">
            <strong>${escapeHTML(restaurant.name)}</strong>
            <div class="item-detail">
              <span>${escapeHTML(restaurant.address)}</span>
              <span>${menuCount} dish${menuCount === 1 ? "" : "es"}</span>
            </div>
          </div>
          <span class="badge created">Open</span>
        </article>
      `;
    },
  );
}

function renderClientMenu() {
  renderList(
    clientMenuList,
    state.menuItems,
    "No dishes available yet",
    (item) => {
      const restaurant = getRestaurant(item.restaurant_id);
      return `
        <article class="client-menu-card">
          <div>
            <strong>${escapeHTML(item.name)}</strong>
            <span>${escapeHTML(restaurant?.name || `Restaurant #${item.restaurant_id}`)}</span>
          </div>
          <strong>${escapeHTML(formatMoney(item.price))}</strong>
        </article>
      `;
    },
  );
}

function renderClientWorkspace() {
  renderChoices();
  renderClientRestaurants();
  renderClientMenu();
}

async function loadRestaurants() {
  const restaurants = await api("/restaurants", { auth: false });
  state.restaurants = Array.isArray(restaurants) ? restaurants : [];
  markUpdated();
  renderWorkspace();
}

async function loadMenu() {
  const items = await api("/menu-items", { auth: false });
  state.menuItems = Array.isArray(items) ? items : [];
  markUpdated();
  renderWorkspace();
}

async function loadOrders() {
  const orders = await api("/orders");
  state.orders = Array.isArray(orders) ? orders : [];
  markUpdated();
  renderWorkspace();
}

async function refreshAll() {
  await Promise.allSettled([
    checkHealth(),
    checkNotificationHealth(),
    loadRestaurants(),
    loadMenu(),
    loadOrders(),
  ]);
  renderWorkspace();
}

async function refreshClient() {
  await Promise.allSettled([
    checkHealth(),
    loadRestaurants(),
    loadMenu(),
  ]);
  renderClientWorkspace();
}

async function refreshForProfile(profile) {
  if (profile?.role === "admin") {
    await refreshAll();
    return;
  }

  await refreshClient();
}

async function enterWithStoredToken() {
  await checkHealth();

  if (!token) {
    showAuth();
    return;
  }

  try {
    const profile = await api("/profile");
    showApp(profile);
    await refreshForProfile(profile);
  } catch (error) {
    token = "";
    localStorage.removeItem("food_delivery_token");
    showAuth("Session expired. Please login again.");
  }
}

loginTab.addEventListener("click", () => setAuthMode("login"));
registerTab.addEventListener("click", () => setAuthMode("register"));

authForm.addEventListener("submit", async (event) => {
  event.preventDefault();
  const payload = formData(event.currentTarget);
  authSubmit.disabled = true;

  try {
    if (authMode === "register") {
      await api("/register", {
        method: "POST",
        body: JSON.stringify(payload),
        auth: false,
      });
      setAuthMode("login");
      authOutput.textContent = "Client account created. Login with this username.";
      showToast("Account created");
      return;
    }

    const data = await api("/login", {
      method: "POST",
      body: JSON.stringify(payload),
      auth: false,
    });
    token = data.token;
    localStorage.setItem("food_delivery_token", token);
    const profile = await api("/profile");
    showApp(profile);
    await refreshForProfile(profile);
    showToast("Logged in");
  } catch (error) {
    authOutput.textContent = error.message;
    showToast(error.message, true);
  } finally {
    authSubmit.disabled = false;
  }
});

function logout() {
  token = "";
  state.profile = null;
  localStorage.removeItem("food_delivery_token");
  setAuthMode("login");
  showAuth("Logged out.");
  showToast("Logged out");
}

document.querySelectorAll(".logout-button").forEach((button) => {
  button.addEventListener("click", logout);
});

document.querySelector("#restaurant-form").addEventListener("submit", async (event) => {
  event.preventDefault();
  const payload = formData(event.currentTarget);

  try {
    await api("/restaurants", { method: "POST", body: JSON.stringify(payload) });
    event.currentTarget.reset();
    await loadRestaurants();
    showToast("Restaurant created");
  } catch (error) {
    showToast(error.message, true);
  }
});

document.querySelector("#menu-form").addEventListener("submit", async (event) => {
  event.preventDefault();
  const payload = formData(event.currentTarget);
  payload.price = Number(payload.price);
  payload.restaurant_id = Number(payload.restaurant_id);

  try {
    await api("/menu-items", { method: "POST", body: JSON.stringify(payload) });
    event.currentTarget.reset();
    await loadMenu();
    showToast("Menu item created");
  } catch (error) {
    showToast(error.message, true);
  }
});

document.querySelector("#order-form").addEventListener("submit", async (event) => {
  event.preventDefault();
  const payload = formData(event.currentTarget);
  const body = {
    user_name: payload.user_name,
    items: [{
      menu_item_id: Number(payload.menu_item_id),
      quantity: Number(payload.quantity),
    }],
  };

  try {
    await api("/orders", { method: "POST", body: JSON.stringify(body) });
    event.currentTarget.reset();
    await loadOrders();
    showToast("Order created");
  } catch (error) {
    showToast(error.message, true);
  }
});

clientOrderForm.addEventListener("submit", async (event) => {
  event.preventDefault();
  const payload = formData(event.currentTarget);
  const body = {
    user_name: state.profile?.username || "Client",
    items: [{
      menu_item_id: Number(payload.menu_item_id),
      quantity: Number(payload.quantity),
    }],
  };

  try {
    await api("/orders", { method: "POST", body: JSON.stringify(body) });
    event.currentTarget.reset();
    event.currentTarget.querySelector("[name='quantity']").value = "1";
    await refreshClient();
    showToast("Order placed");
  } catch (error) {
    showToast(error.message, true);
  }
});

document.querySelector("#status-form").addEventListener("submit", async (event) => {
  event.preventDefault();
  const payload = formData(event.currentTarget);

  try {
    await api(`/orders/${payload.order_id}/status`, {
      method: "PUT",
      body: JSON.stringify({ status: payload.status }),
    });
    await loadOrders();
    showToast("Status updated");
  } catch (error) {
    showToast(error.message, true);
  }
});

document.querySelector("#refresh-all").addEventListener("click", refreshAll);
document.querySelector("#refresh-restaurants").addEventListener("click", loadRestaurants);
document.querySelector("#refresh-menu").addEventListener("click", loadMenu);
document.querySelector("#refresh-orders").addEventListener("click", loadOrders);
document.querySelector("#client-refresh").addEventListener("click", refreshClient);

setAuthMode("login");
enterWithStoredToken();
