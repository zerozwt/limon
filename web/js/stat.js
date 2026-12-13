function formatSize(size) {
  const KB = 1024.0;
  const MB = KB * 1024.0;
  const GB = MB * 1024.0;
  const TB = GB * 1024.0;

  let v = Number(size);

  if (v < KB) return `${v} Bytes`;
  if (v < MB) return `${(v/KB).toFixed(1)} KB`;
  if (v < GB) return `${(v/MB).toFixed(1)} MB`;
  if (v < TB) return `${(v/GB).toFixed(1)} GB`;

  return `${(v/TB).toFixed(1)} TB`;
}

function renderCPU(data) {
  if (data.model) document.querySelector("#cpu > h2").textContent = "CPU: " + data.model;

  let frag = document.createDocumentFragment();

  let tryGetCanvasList = (cls) => {
    let container = document.querySelector(`div.${cls}`);
    if (container) {
      return container.querySelectorAll("canvas");
    }
    return [];
  };

  let checkReuse = (cls, list) => {
    let canvasList = tryGetCanvasList(cls);
    return (list ? list.length : 0) == canvasList.length && canvasList.length > 0; // list could be null
  };
  let reuse = checkReuse("cpu-temp", data.temperature) && checkReuse("cpu-load", data.load);

  if (data.temperature) {
    let canvasList = tryGetCanvasList("cpu-temp");

    let t = document.querySelector("#tileflow").content.cloneNode(true);
    t.querySelector("div.tileflow").classList.add("cpu-temp");
    t.querySelector("h3").textContent = "温度检测";
    data.temperature.forEach((item, idx) => {
      let canvas = reuse ? canvasList[idx] : document.createElement("canvas");
      if (!reuse) {
        canvas.setAttribute("class", "tile");
        canvas.width = 300;
        canvas.height = 180;
      }
      drawTemperature(canvas, Number(item.temperature), item.name);
      if (!reuse) t.querySelector("div.tiles").appendChild(canvas);
    });
    if (!reuse) frag.appendChild(t)
  }

  if (data.load) {
    let canvasList = tryGetCanvasList("cpu-load");

    let t = document.querySelector("#tileflow").content.cloneNode(true);
    t.querySelector("div.tileflow").classList.add("cpu-load");
    t.querySelector("h3").textContent = "核心负载";
    data.load.forEach((item, idx) => {
      let canvas = reuse ? canvasList[idx] : document.createElement("canvas");
      if (!reuse) {
        canvas.setAttribute("class", "tile");
        canvas.width = 300;
        canvas.height = 180;
      }
      drawSemiCircleGauge(canvas, Number(item.load), item.name);
      if (!reuse) t.querySelector("div.tiles").appendChild(canvas);
    });
    if (!reuse) frag.appendChild(t);
  }

  if (!reuse) document.querySelector("#cpu > div.content").replaceChildren(frag);
}

function renderMem(data) {
  const total = data.total;
  const used = data.used * 1.0 / total;
  const cached = (data.buffers + data.cached + data.sreclaimable) * 1.0 / total;

  let canvas = document.createElement("canvas");
  canvas.setAttribute("class", "bar");
  canvas.width = 800;
  canvas.height = 120;

  drawProgressWithLabels(canvas, used, cached, [
    {color: '#2563eb', text: `已用：${formatSize(data.used*1024)}`},
    {color: '#93c5fd', text: `已缓存：${formatSize((data.buffers + data.cached + data.sreclaimable) * 1024)}`},
    {color: '#e9ecef', text: `总计：${formatSize(total*1024)}`},
  ]);

  let wrapper = document.createElement("div");
  wrapper.setAttribute("class", "wrapper");
  wrapper.appendChild(canvas);
  document.querySelector("#mem > div.content").replaceChildren(wrapper);
}

function renderDisks(data) {
  let frag = document.createDocumentFragment();
  let canvasList = document.querySelector("#disks > div.content").querySelectorAll("canvas");
  let canvasReuse = canvasList.length == data.length;

  data.forEach((item, idx) => {
    const used = item.used_bytes * 1.0 / item.total_bytes;

    let canvas = canvasReuse ? canvasList[idx] : document.createElement("canvas");
    if (!canvasReuse) {
      canvas.setAttribute("class", "bar");
      canvas.width = 800;
      canvas.height = 120;
    }

    drawProgressWithLabels(canvas, used, 0, [
      {color: '#2563eb', text: `已用：${formatSize(item.used_bytes)}`},
      {color: '#e9ecef', text: `总计：${formatSize(item.total_bytes)}`},
      {color: '#000000', text: `设备：${item.device} 挂载点：${item.mount_point} 文件系统：${item.fs_type}`},
    ]);

    if (!canvasReuse) {
      let wrapper = document.createElement("div");
      wrapper.setAttribute("class", "wrapper");
      wrapper.appendChild(canvas);
      frag.appendChild(wrapper);
    }
  });

  if (!canvasReuse) {
    document.querySelector("#disks > div.content").replaceChildren(frag);
  }
}

function renderNet(data) {
  let frag = document.createDocumentFragment();

  data.forEach((item) => {
    let t = document.querySelector("#divrow").content.cloneNode(true);
    let fields = t.querySelectorAll("div.row > div");

    fields[0].textContent = `${item.name}:`;
    fields[1].textContent = `发送数据量：${formatSize(item.tx_bytes)} 发送速度：${formatSize(item.tx_bps)}/s`;
    fields[2].textContent = `接收数据量：${formatSize(item.rx_bytes)} 接收速度：${formatSize(item.rx_bps)}/s`;

    frag.appendChild(t);
  });

  document.querySelector("#net > div.content").replaceChildren(frag);
}

function renderDhcp(data) {
  const board = document.querySelector("#dhcp");
  const content = board.querySelector("div.content");

  // 如果没有 DHCP 租约数据，保持隐藏
  if (!data || data.length === 0) {
    board.style.display = "none";
    return;
  }

  // 有数据时显示面板
  board.style.display = "block";

  const t = document.querySelector("#dhcp-table").content.cloneNode(true);
  const table = t.querySelector("table.dhcp-table");

  const tbody = table.querySelector("tbody");
  data.forEach((item) => {
    const tr = document.createElement("tr");
    const isV6 = item.protocol === "IPv6";

    // 使用 textContent 防止主机名中包含特殊字符引起 XSS
    const tdProto = document.createElement("td");
    tdProto.innerHTML = `<span class="badge ${isV6 ? 'ipv6' : ''}">${item.protocol}</span>`;

    const tdHost = document.createElement("td");
    tdHost.textContent = item.hostname === "*" || !item.hostname ? "(未知主机)" : item.hostname;

    const tdIP = document.createElement("td");
    tdIP.textContent = item.ip;

    const tdMAC = document.createElement("td");
    tdMAC.textContent = item.mac;

    const tdExpire = document.createElement("td");
    tdExpire.textContent = item.expire_time;

    tr.append(tdProto, tdHost, tdIP, tdMAC, tdExpire);
    tbody.appendChild(tr);
  });

  content.replaceChildren(t);
}

function startFetchStat() {
  fetch('/stat')
    .then(response => {
      if (!response.ok) {
        throw new Error(`HTTP 错误! 状态码: ${response.status}`);
      }
      return response.json();
    })
    .then(data => {
      if (data.cpu) renderCPU(data.cpu);
      if (data.mem) renderMem(data.mem);
      if (data.disks) renderDisks(data.disks);
      if (data.net) renderNet(data.net);
      renderDhcp(data.dhcp);
    })
    .catch(error => {
      console.error('请求发生错误:', error);
    })
    .finally(() => {
      // 请求结束后等待 1 秒再次调用自身
      setTimeout(startFetchStat, 1000);
    });
}

window.addEventListener("load", (evt) => {
  startFetchStat();
});