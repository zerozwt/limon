/**
 * 在 Canvas 上绘制带摄氏度符号的温度数值及支持按空格换行的底部文字
 * @param {HTMLCanvasElement} canvas - 目标 canvas 元素
 * @param {number} value - 非负温度数值
 * @param {string} [label=''] - 底部展示的黑色文字内容，格式如 "xxx (yyy)"
 */
function drawTemperature(canvas, value, label = '') {
  // 1. 校验输入是否为非负数
  if (typeof value !== 'number' || isNaN(value) || value < 0) {
    console.error('请输入有效的非负数');
    return;
  }

  const ctx = canvas.getContext('2d');
  if (!ctx) return;

  // 2. 根据数值范围动态确定温度颜色
  let color = '';
  if (value <= 40) {
    color = '#2ecc71'; // 绿色 (40以内)
  } else if (value <= 60) {
    color = '#f1c40f'; // 黄色 (>40 且 <=60)
  } else if (value <= 75) {
    color = '#e67e22'; // 橙色 (>60 且 <=75)
  } else {
    color = '#e74c3c'; // 红色 (>75)
  }

  // 3. 适配高清屏（防止文字和圆弧边缘模糊）
  const dpr = window.devicePixelRatio || 1;
  const cssWidth = canvas.clientWidth || canvas.width;
  const cssHeight = canvas.clientHeight || canvas.height;
  if (canvas.width !== cssWidth * dpr) {
    canvas.width = cssWidth * dpr;
    canvas.height = cssHeight * dpr;
    canvas.style.width = `${cssWidth}px`;
    canvas.style.height = `${cssHeight}px`;
  }
  ctx.save();
  ctx.scale(dpr, dpr);

  // 4. 清空画布
  ctx.clearRect(0, 0, cssWidth, cssHeight);

  const centerX = cssWidth / 2;
  const textLabel = String(label).trim();

  // 5. 预先计算底部文字是否需要按空格换行
  let lines = [];
  if (textLabel) {
    ctx.font = '16px sans-serif';
    const maxWidth = cssWidth - 24; // 左右各留 12px 安全边距
    const textWidth = ctx.measureText(textLabel).width;

    // 超出最大宽度且包含空格时，按最后一个空格拆分（保证 "(yyy)" 作为独立第二行）
    let splitIndex = textLabel.lastIndexOf(' (');
    if (splitIndex == -1) {
      splitIndex = textLabel.lastIndexOf(' ');
    }
    if (textWidth > maxWidth && splitIndex !== -1) {
      lines = [
        textLabel.slice(0, splitIndex),
        textLabel.slice(splitIndex + 1)
      ];
    } else {
      lines = [textLabel];
    }
  }

  // 6. 绘制温度数值（根据底部文字行数动态微调垂直位置）
  let tempY = cssHeight / 2;
  if (lines.length === 1) {
    tempY = cssHeight * 0.42;
  } else if (lines.length === 2) {
    tempY = cssHeight * 0.36;
  }

  ctx.font = 'bold 48px sans-serif';
  ctx.fillStyle = color;
  ctx.textAlign = 'center';
  ctx.textBaseline = 'middle';
  ctx.fillText(`${value}°C`, centerX, tempY);

  // 7. 绘制底部黑色说明文字（支持单行或双行自底向上排布）
  if (lines.length > 0) {
    ctx.font = '16px sans-serif';
    ctx.fillStyle = '#1e293b';
    ctx.textAlign = 'center';
    ctx.textBaseline = 'bottom';

    const bottomPadding = 14; // 底部边距
    const lineHeight = 20;    // 行高

    lines.forEach((line, index) => {
      // 倒序计算每行 Y 坐标，确保最后一行始终贴近 bottomPadding
      const reverseIndex = lines.length - 1 - index;
      const y = cssHeight - bottomPadding - reverseIndex * lineHeight;
      ctx.fillText(line, centerX, y);
    });
  }

  ctx.restore();
}

/**
 * 绘制半圆形仪表盘
 * @param {HTMLCanvasElement} canvas - Canvas 元素
 * @param {number} value - 0 到 100 之间的数字
 * @param {string} [label=''] - 底部展示的黑色文字内容"
 * @param {object} options - 可选样式配置
 */
function drawSemiCircleGauge(canvas, value, label = '', options = {}) {
  // 1. 限制数值范围在 0 - 100 之间
  const clampedValue = Math.max(0, Math.min(100, Number(value) || 0));

  let progressColor = '';
  if (clampedValue <= 50) {
    progressColor = '#22c55e'; // 50以内：绿色
  } else if (clampedValue <= 75) {
    progressColor = '#f97316'; // >50 且 <=75：橙色
  } else {
    progressColor = '#ef4444'; // >75：红色
  }

  // 默认配置项（支持通过 options.progressColor 强制覆盖自动颜色）
  const config = {
    lineWidth: 18,
    bgColor: '#e6ebf1',
    progressColor: progressColor,
    textColor: '#1e293b',
    fontSize: 36,
    ...options
  };

  const ctx = canvas.getContext('2d');

  // 2. 适配高清屏（防止文字和圆弧边缘模糊）
  const dpr = window.devicePixelRatio || 1;
  const cssWidth = canvas.clientWidth || canvas.width;
  const cssHeight = canvas.clientHeight || canvas.height;
  if (canvas.width !== cssWidth * dpr) {
    canvas.width = cssWidth * dpr;
    canvas.height = cssHeight * dpr;
    canvas.style.width = `${cssWidth}px`;
    canvas.style.height = `${cssHeight}px`;
  }
  ctx.save();
  ctx.scale(dpr, dpr);

  // 3. 清空画布
  ctx.clearRect(0, 0, cssWidth, cssHeight);

  // 4. 计算圆心与半径
  const centerX = cssWidth / 2;
  const centerY = cssHeight - 25;
  const radius = Math.min(centerX, centerY) - config.lineWidth;

  const startAngle = Math.PI;
  const endAngle = 2 * Math.PI;
  const progressAngle = startAngle + (clampedValue / 100) * Math.PI;

  // 5. 绘制底部灰色背景半圆轨道
  ctx.beginPath();
  ctx.arc(centerX, centerY, radius, startAngle, endAngle, false);
  ctx.lineWidth = config.lineWidth;
  ctx.strokeStyle = config.bgColor;
  ctx.lineCap = 'round';
  ctx.stroke();

  // 6. 绘制进度半圆弧（按区间自动变色）
  if (clampedValue > 0) {
    ctx.beginPath();
    ctx.arc(centerX, centerY, radius, startAngle, progressAngle, false);
    ctx.lineWidth = config.lineWidth;
    ctx.strokeStyle = config.progressColor;
    ctx.lineCap = 'round';
    ctx.stroke();
  }

  // 7. 在半圆中间绘制数字 + 百分号
  ctx.fillStyle = config.textColor;
  ctx.font = `bold ${config.fontSize}px sans-serif`;
  ctx.textAlign = 'center';
  ctx.textBaseline = 'bottom';
  ctx.fillText(`${Math.round(clampedValue)}%`, centerX, centerY + 5);

  // 8. 在底部绘制标签文本
  const textLabel = String(label).trim();
  if (textLabel) {
    ctx.font = '16px sans-serif';
    ctx.textAlign = 'center';
    ctx.textBaseline = 'bottom';
    ctx.fillText(textLabel, centerX, cssHeight - 6);
  }

  ctx.restore();
}

/**
 * 在 Canvas 上绘制双段进度条及自适应换行的居中图例
 * @param {HTMLCanvasElement} canvas - 目标 canvas 元素
 * @param {number} used - 已使用比例 (0 ~ 1)
 * @param {number} cached - 缓存比例 (0 ~ 1)，且 used + cached <= 1
 * @param {Array<{color: string, text: string}>} labels - 图例数组
 */
function drawProgressWithLabels(canvas, used, cached, labels = []) {
  const ctx = canvas.getContext('2d');
  if (!ctx) return;

  // 1. 适配高清屏（防止文字和边框模糊）
  const dpr = window.devicePixelRatio || 1;
  const cssWidth = canvas.clientWidth || canvas.width;
  const cssHeight = canvas.clientHeight || canvas.height;
  if (canvas.width !== cssWidth * dpr) {
    canvas.width = cssWidth * dpr;
    canvas.height = cssHeight * dpr;
    canvas.style.width = `${cssWidth}px`;
    canvas.style.height = `${cssHeight}px`;
  }
  ctx.save();
  ctx.scale(dpr, dpr);

  // 清空画布
  ctx.clearRect(0, 0, cssWidth, cssHeight);

  // 2. 样式与布局配置（可根据需要微调）
  const config = {
    paddingX: 16,          // 左右内边距
    paddingTop: 16,        // 顶部内边距
    barHeight: 20,         // 进度条高度
    barBgColor: '#e9ecef', // 进度条底色
    usedColor: '#2563eb',  // used 蓝色
    cachedColor: '#93c5fd',// cached 浅蓝色
    gapBarToLabels: 16,    // 进度条与图例之间的间距
    fontSize: 13,          // 字体大小(px)
    fontFamily: 'system-ui, -apple-system, sans-serif',
    textColor: '#333333',  // 文本颜色
    boxToTextGap: 6,       // 色块与右侧文本的间距
    itemGap: 16,           // 同一行内，相邻两个图例项的间距
    lineHeight: 22         // 图例每行的行高
  };

  // 3. 绘制横向进度条
  const barWidth = cssWidth - config.paddingX * 2;
  const barX = config.paddingX;
  const barY = config.paddingTop;

  // 绘制背景槽
  ctx.fillStyle = config.barBgColor;
  ctx.fillRect(barX, barY, barWidth, config.barHeight);

  // 绘制 used 进度（蓝色）
  const safeUsed = Math.max(0, Math.min(1, used));
  const usedWidth = barWidth * safeUsed;
  if (usedWidth > 0) {
    ctx.fillStyle = config.usedColor;
    ctx.fillRect(barX, barY, usedWidth, config.barHeight);
  }

  // 绘制 cached 进度（浅蓝色，紧贴 used 右侧）
  const safeCached = Math.max(0, Math.min(1 - safeUsed, cached));
  const cachedWidth = barWidth * safeCached;
  if (cachedWidth > 0) {
    ctx.fillStyle = config.cachedColor;
    ctx.fillRect(barX + usedWidth, barY, cachedWidth, config.barHeight);
  }

  // 4. 计算 labels 的自动换行分组
  if (!labels || labels.length === 0) return;

  ctx.font = `${config.fontSize}px ${config.fontFamily}`;
  ctx.textBaseline = 'middle';

  const boxSize = config.fontSize; // 正方形边长与文本等高
  const maxLineWidth = cssWidth - config.paddingX * 2;
  
  const lines = []; // 存放每一行的图例数据: { items: [], totalWidth: number }
  let currentLine = { items: [], totalWidth: 0 };

  labels.forEach((item) => {
    const textWidth = ctx.measureText(item.text).width;
    // 单个图例总宽度 = 正方形宽度 + 块字间距 + 文本宽度
    const itemWidth = boxSize + config.boxToTextGap + textWidth;

    // 判断当前行是否还能放下这个 item（如果当前行已经有元素，需要加上 itemGap）
    const neededWidth = currentLine.items.length > 0 
      ? currentLine.totalWidth + config.itemGap + itemWidth 
      : itemWidth;

    if (neededWidth <= maxLineWidth || currentLine.items.length === 0) {
      // 放得下，或者当前行为空（防止单个超长文本死循环）
      currentLine.items.push({ ...item, itemWidth });
      currentLine.totalWidth = neededWidth;
    } else {
      // 放不下，将当前行推入结果，并开启新的一行
      lines.push(currentLine);
      currentLine = {
        items: [{ ...item, itemWidth }],
        totalWidth: itemWidth
      };
    }
  });

  // 把最后一行加入数组
  if (currentLine.items.length > 0) {
    lines.push(currentLine);
  }

  // 5. 居中绘制每一行的 labels
  const startY = barY + config.barHeight + config.gapBarToLabels;

  lines.forEach((line, lineIndex) => {
    // 计算当前行居中的起始 X 坐标
    let currentX = (cssWidth - line.totalWidth) / 2;
    // 计算当前行的垂直中心 Y 坐标
    const centerY = startY + lineIndex * config.lineHeight + config.lineHeight / 2;

    line.items.forEach((item) => {
      const boxY = centerY - boxSize / 2;

      // 填充颜色正方形
      ctx.fillStyle = item.color;
      ctx.fillRect(currentX, boxY, boxSize, boxSize);

      // 绘制 1px 黑色边框（+0.5 偏移使 1px 物理像素线条锐利不发虚）
      ctx.strokeStyle = '#000000';
      ctx.lineWidth = 1;
      ctx.strokeRect(
        Math.floor(currentX) + 0.5, 
        Math.floor(boxY) + 0.5, 
        boxSize, 
        boxSize
      );

      // 绘制右侧文本
      const textX = currentX + boxSize + config.boxToTextGap;
      ctx.fillStyle = config.textColor;
      ctx.fillText(item.text, textX, centerY);

      // 移动 X 坐标到下一个图例的起点
      currentX += item.itemWidth + config.itemGap;
    });
  });

  ctx.restore();
}
