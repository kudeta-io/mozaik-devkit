// Documents received per month, from the intake dataset's named query documents_by_month.
// Every state is shown in the page: loading, no rows, an error with its code, or the chart.
(function () {
  "use strict";

  var DATASET = "intake"; // the runtime name; permissions.datasets may name it by key (intake-data)
  var QUERY = "documents_by_month";
  var YEAR_KEY = "year"; // remembered per viewer with storage.get/set

  var mozaik = null;
  var rows = []; // [{ month: "2026-01", documents: 42 }]

  var yearSelect = document.getElementById("year");
  var exportButton = document.getElementById("export");
  var statusLine = document.getElementById("status");
  var chart = document.getElementById("chart");

  function showStatus(text, kind) {
    statusLine.textContent = text;
    statusLine.className = "status" + (kind ? " " + kind : "");
    statusLine.hidden = false;
    chart.hidden = true;
  }

  function showError(error) {
    // error.code is stable (forbidden, not_found, failed, ...); the message is for people.
    var code = error && error.code ? error.code + ": " : "";
    showStatus("Could not load the data. " + code + ((error && error.message) || error), "error");
  }

  // A query result has columns [{ name, type }] and rows [[...]]: turn each row into an object.
  function toObjects(result) {
    var names = result.columns.map(function (column) {
      return column.name;
    });
    return result.rows.map(function (row) {
      var item = {};
      names.forEach(function (name, i) {
        item[name] = row[i];
      });
      return item;
    });
  }

  function svg(name, attributes, parent) {
    var element = document.createElementNS("http://www.w3.org/2000/svg", name);
    Object.keys(attributes).forEach(function (key) {
      element.setAttribute(key, attributes[key]);
    });
    if (parent) parent.appendChild(element);
    return element;
  }

  // Bars drawn with SVG attributes (x, y, width, height, class): style="…" would be ignored.
  function drawChart() {
    var width = 640;
    var height = 260;
    var bottom = 24;
    var max = Math.max.apply(null, rows.map(function (r) { return Number(r.documents); }).concat([1]));
    var slot = width / rows.length;
    var root = svg("svg", { viewBox: "0 0 " + width + " " + height, role: "img", "aria-label": "Documents per month" });
    rows.forEach(function (r, i) {
      var barHeight = Math.round(((height - bottom - 16) * Number(r.documents)) / max);
      var x = i * slot + slot * 0.15;
      var bar = svg("rect", { x: x, y: height - bottom - barHeight, width: slot * 0.7, height: barHeight, class: "bar" }, root);
      svg("title", {}, bar).textContent = r.month + ": " + r.documents;
      svg("text", { x: x + slot * 0.35, y: height - bottom - barHeight - 4, class: "value" }, root).textContent = r.documents;
      svg("text", { x: x + slot * 0.35, y: height - 6, class: "label" }, root).textContent = r.month.slice(5);
    });
    chart.replaceChildren(root);
    chart.hidden = false;
    statusLine.hidden = true;
  }

  async function load() {
    var year = Number(yearSelect.value);
    exportButton.disabled = true;
    showStatus("Loading…");
    try {
      var result = await mozaik.datasets.query(DATASET, QUERY, { year: year });
      rows = toObjects(result);
    } catch (error) {
      rows = [];
      showError(error);
      return;
    }
    if (!rows.length) {
      showStatus("No documents recorded for " + year + ".", "empty");
      return;
    }
    drawChart();
    exportButton.disabled = false;
  }

  function csvCell(value) {
    var text = value == null ? "" : String(value);
    return /[";\n]/.test(text) ? '"' + text.replace(/"/g, '""') + '"' : text;
  }

  // host.download asks the viewer first: call it from a click, and treat "cancelled" as normal.
  exportButton.addEventListener("click", async function () {
    var lines = ["month;documents"].concat(
      rows.map(function (r) {
        return csvCell(r.month) + ";" + csvCell(r.documents);
      })
    );
    try {
      await mozaik.host.download("intake-" + yearSelect.value + ".csv", "﻿" + lines.join("\n"));
    } catch (error) {
      if (error.code !== "cancelled") showError(error);
    }
  });

  yearSelect.addEventListener("change", function () {
    mozaik.storage.set(YEAR_KEY, Number(yearSelect.value)).catch(function () {
      // Not remembering the year is not worth an error on the page.
    });
    load();
  });

  async function start() {
    try {
      // This page shows every error itself, so the workspace need not repeat failed calls.
      mozaik = await window.mozaikConnect({ handlesErrors: true });
    } catch (error) {
      showError(error); // the page is not inside the workspace, or the workspace did not answer
      return;
    }
    document.documentElement.setAttribute("data-theme", mozaik.context.theme);
    // Follow the workspace when the viewer switches the theme while the app is open.
    mozaik.onContextChange(function (context) {
      document.documentElement.setAttribute("data-theme", context.theme);
    });
    var current = new Date().getFullYear();
    for (var y = current; y > current - 5; y--) {
      var option = document.createElement("option");
      option.value = option.textContent = String(y);
      yearSelect.appendChild(option);
    }
    var saved = await mozaik.storage.get(YEAR_KEY).catch(function () {
      return null;
    });
    if (saved && saved <= current && saved > current - 5) yearSelect.value = String(saved);
    load();
  }

  if (!window.mozaikConnect) {
    showStatus("The Mozaik app SDK did not load: check mozaik-app-sdk.js in the bundle.", "error");
  } else {
    start();
  }
})();
