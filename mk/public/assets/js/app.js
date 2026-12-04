/*
 * LaukPauk.id admin and merchant panels: sidebar state, inbox polling, image
 * previews, the rich-text editor and dashboard charts. Plain JavaScript; jQuery
 * is only loaded on pages with a rich-text editor, because Summernote needs it.
 */
(() => {
  'use strict';

  const body = document.body;

  // Sidebar: highlight the link for the current page and open its group.
  const markActiveMenu = () => {
    const links = [...document.querySelectorAll('#menu a[href]')];
    if (!links.length) return;
    const path = location.pathname.replace(/\/+$/, '') || '/';
    let best = null;
    let bestLength = -1;
    for (const link of links) {
      const href = new URL(link.href, location.origin).pathname.replace(/\/+$/, '') || '/';
      const matches = path === href || path.startsWith(`${href}/`);
      if (matches && href.length > bestLength) {
        best = link;
        bestLength = href.length;
      }
    }
    if (!best) return;
    best.classList.add('active');
    best.setAttribute('aria-current', 'page');
    const group = best.closest('.collapse');
    if (group) {
      group.classList.add('show');
      const toggle = document.querySelector(`[data-bs-target="#${group.id}"]`);
      if (toggle) {
        toggle.classList.remove('collapsed');
        toggle.classList.add('has-active');
        toggle.setAttribute('aria-expanded', 'true');
      }
    }
  };

  // Inbox: unread messages and notifications in the top bar, refreshed every minute.
  const startInbox = () => {
    const inbox = document.getElementById('inbox');
    const url = body.dataset.inboxUrl;
    if (!inbox || !url) return;
    setInterval(async () => {
      try {
        const response = await fetch(url, { credentials: 'same-origin' });
        const payload = JSON.parse(await response.text());
        inbox.innerHTML = payload.data;
      } catch {
        location.href = `${body.dataset.signInUrl}?next=${encodeURIComponent(location.pathname + location.search)}`;
      }
    }, 60000);
  };

  document.addEventListener('click', async (event) => {
    const notification = event.target.closest('.notification[data-id]');
    if (!notification) return;
    event.preventDefault();
    const url = body.dataset.notificationReadUrl.replace('{id}', encodeURIComponent(notification.dataset.id));
    try {
      await fetch(url, { credentials: 'same-origin', method: 'POST' });
    } finally {
      location.href = notification.dataset.targetUrl;
    }
  });

  // Image preview: links with .image-popup-no-margins or data-lightbox open their image in a modal.
  let lightbox;
  document.addEventListener('click', (event) => {
    const link = event.target.closest('a.image-popup-no-margins, a[data-lightbox]');
    if (!link || event.ctrlKey || event.metaKey || event.shiftKey) return;
    event.preventDefault();
    if (!lightbox) {
      const element = document.createElement('div');
      element.className = 'modal fade';
      element.tabIndex = -1;
      element.setAttribute('aria-label', 'Gambar');
      element.innerHTML = `
        <div class="modal-dialog modal-dialog-centered modal-xl">
          <div class="modal-content bg-transparent border-0">
            <div class="text-end mb-2"><button type="button" class="btn-close btn-close-white" data-bs-dismiss="modal" aria-label="Tutup"></button></div>
            <img class="img-fluid mx-auto d-block rounded lightbox-image" alt="">
          </div>
        </div>`;
      body.append(element);
      lightbox = { element, modal: new bootstrap.Modal(element), image: element.querySelector('img') };
    }
    lightbox.image.src = link.href;
    lightbox.modal.show();
  });

  // Rich-text editor (Summernote, which needs jQuery), loaded only where a page has one.
  const loadScript = (src) => new Promise((resolve, reject) => {
    const script = document.createElement('script');
    script.src = src;
    script.onload = resolve;
    script.onerror = () => reject(new Error(`Failed to load ${src}`));
    document.head.append(script);
  });

  const startEditors = async () => {
    const editors = document.querySelectorAll('.summernote, [data-plugin-summernote]');
    if (!editors.length) return;
    const stylesheet = document.createElement('link');
    stylesheet.rel = 'stylesheet';
    stylesheet.href = '/assets/vendor/summernote/summernote-bs5.min.css';
    document.head.append(stylesheet);
    await loadScript('/assets/vendor/jquery/jquery.min.js');
    for (const [name, plugin] of Object.entries({ tooltip: 'Tooltip', popover: 'Popover', dropdown: 'Dropdown', modal: 'Modal', collapse: 'Collapse' })) {
      window.jQuery.fn[name] = window.bootstrap[plugin].jQueryInterface;
      window.jQuery.fn[name].Constructor = window.bootstrap[plugin];
    }
    await loadScript('/assets/vendor/summernote/summernote-bs5.min.js');
    await loadScript('/assets/vendor/summernote/lang/summernote-id-ID.min.js');
    for (const editor of editors) {
      window.jQuery(editor).summernote({
        lang: 'id-ID',
        height: Number(editor.dataset.height) || 180,
        placeholder: editor.getAttribute('placeholder') || '',
        toolbar: [
          ['style', ['style']],
          ['font', ['bold', 'italic', 'underline', 'clear']],
          ['para', ['ul', 'ol', 'paragraph']],
          ['insert', ['link', 'table']],
          ['view', ['codeview']],
        ],
      });
    }
  };

  // Dashboard charts drawn as SVG: data-chart="bar" with data-points='[["label", value], …]',
  // or data-chart="line" with data-series='[{"label": …, "color": …, "data": [[x, y], …]}, …]'
  // and optional data-labels='["Jan", …]' (or data-x="month" for month numbers) for the x axis.
  const svg = (name, attributes = {}) => {
    const element = document.createElementNS('http://www.w3.org/2000/svg', name);
    for (const [key, value] of Object.entries(attributes)) element.setAttribute(key, value);
    return element;
  };

  const niceMax = (value) => {
    if (value <= 0) return 1;
    const magnitude = 10 ** Math.floor(Math.log10(value));
    for (const step of [1, 2, 2.5, 5, 10]) {
      if (value <= step * magnitude) return step * magnitude;
    }
    return 10 * magnitude;
  };

  const drawAxes = (root, width, height, pad, max, labels) => {
    const plotHeight = height - pad.top - pad.bottom;
    for (let i = 0; i <= 4; i++) {
      const y = pad.top + plotHeight - (plotHeight * i) / 4;
      root.append(svg('line', { class: 'grid', x1: pad.left, x2: width - pad.right, y1: y, y2: y }));
      const text = svg('text', { x: pad.left - 6, y: y + 4, 'text-anchor': 'end' });
      text.textContent = Math.round((max * i) / 4).toLocaleString('id-ID');
      root.append(text);
    }
    const plotWidth = width - pad.left - pad.right;
    const every = Math.max(1, Math.ceil(labels.length / 12));
    labels.forEach((label, i) => {
      if (i % every) return;
      const x = pad.left + (plotWidth * (i + 0.5)) / labels.length;
      const text = svg('text', { x, y: height - pad.bottom + 16, 'text-anchor': 'middle' });
      text.textContent = label;
      root.append(text);
    });
  };

  const drawBarChart = (element) => {
    const points = JSON.parse(element.dataset.points || '[]');
    const color = element.dataset.color || '#198754';
    const width = element.clientWidth || 600;
    const height = element.clientHeight || 256;
    const pad = { top: 10, right: 10, bottom: 26, left: 44 };
    const max = niceMax(Math.max(0, ...points.map((point) => Number(point[1]))));
    const root = svg('svg', { viewBox: `0 0 ${width} ${height}`, role: 'img', 'aria-label': element.getAttribute('aria-label') || '' });
    drawAxes(root, width, height, pad, max, points.map((point) => String(point[0])));
    const plotWidth = width - pad.left - pad.right;
    const plotHeight = height - pad.top - pad.bottom;
    const slot = plotWidth / Math.max(1, points.length);
    points.forEach(([label, value], i) => {
      const barHeight = (plotHeight * Number(value)) / max;
      const rect = svg('rect', {
        x: pad.left + slot * i + slot * 0.15,
        y: pad.top + plotHeight - barHeight,
        width: Math.max(1, slot * 0.7),
        height: barHeight,
        rx: 2,
        fill: color,
      });
      const title = svg('title');
      title.textContent = `${label}: ${Number(value).toLocaleString('id-ID')}`;
      rect.append(title);
      root.append(rect);
    });
    element.replaceChildren(root);
  };

  const drawLineChart = (element) => {
    const series = JSON.parse(element.dataset.series || '[]');
    let labels = JSON.parse(element.dataset.labels || '[]');
    if (!labels.length && element.dataset.x === 'month' && series.length) {
      const format = new Intl.DateTimeFormat('id-ID', { month: 'short' });
      labels = series[0].data.map((point) => format.format(new Date(2000, Number(point[0]) - 1, 1)));
    }
    const width = element.clientWidth || 600;
    const height = element.clientHeight || 256;
    const pad = { top: 10, right: 10, bottom: 26, left: 44 };
    const count = Math.max(labels.length, ...series.map((item) => item.data.length), 1);
    const axisLabels = labels.length ? labels : Array.from({ length: count }, (_, i) => String(i + 1));
    const max = niceMax(Math.max(0, ...series.flatMap((item) => item.data.map((point) => Number(point[1])))));
    const root = svg('svg', { viewBox: `0 0 ${width} ${height}`, role: 'img', 'aria-label': element.getAttribute('aria-label') || '' });
    drawAxes(root, width, height, pad, max, axisLabels);
    const plotWidth = width - pad.left - pad.right;
    const plotHeight = height - pad.top - pad.bottom;
    for (const item of series) {
      const coordinates = item.data.map((point, i) => [
        pad.left + (plotWidth * (i + 0.5)) / count,
        pad.top + plotHeight - (plotHeight * Number(point[1])) / max,
      ]);
      root.append(svg('polyline', {
        points: coordinates.map((xy) => xy.join(',')).join(' '),
        fill: 'none',
        stroke: item.color,
        'stroke-width': 2,
      }));
      coordinates.forEach(([x, y], i) => {
        const dot = svg('circle', { cx: x, cy: y, r: 3, fill: item.color });
        const title = svg('title');
        title.textContent = `${item.label} (${axisLabels[i] ?? i + 1}): ${Number(item.data[i][1]).toLocaleString('id-ID')}`;
        dot.append(title);
        root.append(dot);
      });
    }
    element.replaceChildren(root);
    if (series.length && element.dataset.legend) {
      const legend = document.getElementById(element.dataset.legend);
      if (legend) {
        legend.replaceChildren(...series.map((item) => {
          const span = document.createElement('span');
          span.style.setProperty('--legend-color', item.color);
          span.textContent = item.label;
          return span;
        }));
      }
    }
  };

  const drawCharts = () => {
    document.querySelectorAll('[data-chart="bar"]').forEach(drawBarChart);
    document.querySelectorAll('[data-chart="line"]').forEach(drawLineChart);
  };

  // Chart switcher: a select whose value is the id of the chart to show.
  document.addEventListener('change', (event) => {
    const select = event.target.closest('select[data-chart-switch]');
    if (!select) return;
    document.querySelectorAll(select.dataset.chartSwitch).forEach((chart) => {
      chart.hidden = chart.id !== select.value;
    });
    drawCharts();
  });

  let resizeTimer;
  window.addEventListener('resize', () => {
    clearTimeout(resizeTimer);
    resizeTimer = setTimeout(drawCharts, 150);
  });

  markActiveMenu();
  startInbox();
  drawCharts();
  startEditors().catch((error) => console.error(error));
})();
