const CATEGORIES = ["证卡","手机","电脑","数码","钱包","钥匙","书籍","文具","衣物","箱包","雨伞","水杯","运动","乐器","首饰","其他"];

const $ = (sel) => document.querySelector(sel);

function fillCategory(sel) {
  const s = document.querySelector(sel);
  CATEGORIES.forEach(c => {
    const o = document.createElement("option");
    o.value = c; o.textContent = c;
    s.appendChild(o);
  });
}

function showView(name) {
  document.querySelectorAll(".view").forEach(v => v.classList.add("hidden"));
  document.querySelectorAll("nav button").forEach(b => b.classList.remove("active"));
  $("#view-" + name).classList.remove("hidden");
  document.querySelector(`nav button[data-view="${name}"]`).classList.add("active");
}

function api(path, opts = {}) {
  const headers = { "Content-Type": "application/json" };
  const uid = localStorage.getItem("uid") || "anonymous";
  const role = localStorage.getItem("role") || "user";
  headers["X-User-Id"] = uid;
  headers["X-User-Role"] = role;
  return fetch(path, { ...opts, headers: { ...headers, ...(opts.headers || {}) } })
    .then(r => r.json().then(d => ({ ok: r.ok, status: r.status, data: d })));
}

let page = 1;

async function loadItems() {
  const type = $("#f-type").value, category = $("#f-category").value,
        keyword = $("#f-keyword").value, status = $("#f-status").value;
  const qs = new URLSearchParams({ page, page_size: 10 });
  if (type) qs.set("type", type);
  if (category) qs.set("category", category);
  if (keyword) qs.set("keyword", keyword);
  if (status) qs.set("status", status);
  const res = await api("/api/v1/items?" + qs);
  const list = $("#item-list");
  list.innerHTML = "";
  (res.data.items || []).forEach(it => {
    const li = document.createElement("li");
    li.className = "item";
    li.innerHTML = `<strong>${it.title}</strong> [${it.item_type}] ${it.category} · ${it.location} · ${it.status}`;
    li.onclick = () => loadDetail(it.id);
    list.appendChild(li);
  });
  const total = res.data.total || 0;
  $("#pager").innerHTML = `共 ${total} 条，第 ${page} 页 ` +
    `<button ${page<=1?'disabled':''} onclick="page--;loadItems()">上一页</button>` +
    `<button onclick="page++;loadItems()">下一页</button>`;
}

async function loadDetail(id) {
  showView("detail");
  const res = await api("/api/v1/items/" + id);
  const it = res.data;
  $("#detail-panel").innerHTML = `<h2>${it.title}</h2>
    <p>类型:${it.item_type} 类别:${it.category} 地点:${it.location} 状态:${it.status}</p>
    <p>联系方式:${it.contact_value} (${it.contact_type})</p>
    <p>描述:${it.description || "-"}</p>`;
  $("#c-item-id").value = id;
  const logs = await api(`/api/v1/items/${id}/changelogs`);
  const ul = $("#changelog-list");
  ul.innerHTML = "";
  (logs.data.changelogs || []).forEach(l => {
    const li = document.createElement("li");
    li.textContent = `${l.operation} ${l.field}: ${l.old_value} -> ${l.new_value} by ${l.operator_name} @ ${l.created_at}`;
    ul.appendChild(li);
  });
}

async function loadAdmin() {
  showView("admin");
  const res = await api("/api/v1/items?page=1&page_size=50");
  const panel = $("#admin-panel");
  panel.innerHTML = "";
  (res.data.items || []).forEach(it => {
    const div = document.createElement("div");
    div.className = "admin-item";
    div.innerHTML = `<strong>#${it.id} ${it.title}</strong> [${it.status}]`;
    it.actions = it.actions || {};
    const statusBtn = document.createElement("button");
    statusBtn.textContent = "关闭";
    statusBtn.onclick = async () => {
      await api(`/api/v1/items/${it.id}/status`, { method: "POST", body: JSON.stringify({ status: "CLOSED", reason: "管理员关闭" }) });
      loadAdmin();
    };
    div.appendChild(statusBtn);
    panel.appendChild(div);
  });
  // load pending claims for each open item
  for (const it of res.data.items || []) {
    if (it.status !== "OPEN") continue;
    const claims = await api(`/api/v1/items/${it.id}/claims`);
    (claims.data.claims || []).forEach(c => {
      if (c.status !== "PENDING") return;
      const row = document.createElement("div");
      row.className = "claim-row";
      row.innerHTML = `<span>物品#${it.id} 申请#${c.id} ${c.applicant_name}</span>`;
      const yes = document.createElement("button");
      yes.textContent = "通过"; yes.onclick = async () => {
        await api(`/api/v1/claims/${c.id}/review`, { method: "POST", body: JSON.stringify({ action: "approve", note: "审核通过" }) });
        loadAdmin();
      };
      const no = document.createElement("button");
      no.textContent = "驳回"; no.onclick = async () => {
        await api(`/api/v1/claims/${c.id}/review`, { method: "POST", body: JSON.stringify({ action: "reject", note: "审核驳回" }) });
        loadAdmin();
      };
      row.appendChild(yes); row.appendChild(no);
      $("#admin-panel").appendChild(row);
    });
  }
}

document.querySelectorAll("nav button").forEach(b => {
  b.onclick = () => {
    if (b.dataset.view === "search") { loadItems(); showView("search"); }
    else if (b.dataset.view === "publish") showView("publish");
    else if (b.dataset.view === "admin") loadAdmin();
  };
});

$("#search-form").onsubmit = (e) => { e.preventDefault(); page = 1; loadItems(); };

$("#publish-form").onsubmit = async (e) => {
  e.preventDefault();
  const body = {
    item_type: $("#p-type").value,
    title: $("#p-title").value,
    category: $("#p-category").value,
    location: $("#p-location").value,
    contact_name: $("#p-name").value,
    contact_type: $("#p-contact-type").value,
    contact_value: $("#p-contact").value,
    description: $("#p-desc").value,
  };
  const occ = $("#p-occurred").value;
  if (occ) body.occurred_at = new Date(occ).toISOString();
  const res = await api("/api/v1/items", { method: "POST", body: JSON.stringify(body) });
  $("#publish-result").textContent = JSON.stringify(res.data, null, 2);
};

$("#claim-form").onsubmit = async (e) => {
  e.preventDefault();
  const id = $("#c-item-id").value;
  const body = {
    applicant_name: $("#c-name").value,
    contact_type: $("#c-contact-type").value,
    contact_value: $("#c-contact").value,
    feature_desc: $("#c-feature").value,
  };
  const res = await api(`/api/v1/items/${id}/claims`, { method: "POST", body: JSON.stringify(body) });
  alert("申请已提交: " + JSON.stringify(res.data));
  loadDetail(Number(id));
};

fillCategory("#f-category");
fillCategory("#p-category");
if (!localStorage.getItem("uid")) localStorage.setItem("uid", "user-" + Date.now());
showView("search");
loadItems();
