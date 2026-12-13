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

  if (data.temptemperature) {
    let t = document.querySelector("#tileflow").content.cloneNode(true);
    t.querySelector("h3").textContent = "温度检测";
    data.temptemperature.forEach((item) => {
      let canvas = document.createElement("canvas");
      canvas.setAttribute("class", "tile");
      canvas.width = 300;
      canvas.height = 180;
      drawTemperature(canvas, Number(item.temptemperature), item.name);
      t.querySelector("div.tiles").appendChild(canvas);
    });
    frag.appendChild(t)
  }

  if (data.load) {
    let t = document.querySelector("#tileflow").content.cloneNode(true);
    t.querySelector("h3").textContent = "核心负载";
    data.load.forEach((item) => {
      let canvas = document.createElement("canvas");
      canvas.setAttribute("class", "tile");
      canvas.width = 300;
      canvas.height = 180;
      drawSemiCircleGauge(canvas, Number(item.load), item.name);
      t.querySelector("div.tiles").appendChild(canvas);
    });
    frag.appendChild(t);
  }

  document.querySelector("#cpu > div.content").replaceChildren(frag);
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

  data.forEach((item) => {
    const used = item.used_bytes * 1.0 / item.total_bytes;

    let canvas = document.createElement("canvas");
    canvas.setAttribute("class", "bar");
    canvas.width = 800;
    canvas.height = 120;

    drawProgressWithLabels(canvas, used, 0, [
      {color: '#2563eb', text: `已用：${formatSize(item.used_bytes)}`},
      {color: '#e9ecef', text: `总计：${formatSize(item.total_bytes)}`},
      {color: '#000000', text: `设备：${item.device} 挂载点：${item.mount_point} 文件系统：${item.fs_type}`},
    ]);

    let wrapper = document.createElement("div");
    wrapper.setAttribute("class", "wrapper");
    wrapper.appendChild(canvas);
    frag.appendChild(wrapper);
  });

  document.querySelector("#disks > div.content").replaceChildren(frag);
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
      if (data.dhcp) renderDhcp(data.dhcp);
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