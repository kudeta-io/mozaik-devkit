/*
 * Mozaik app SDK (bridge apiVersion 1). Copy this file into your app bundle and load it with a
 * relative <script src="mozaik-app-sdk.js"></script>; apps cannot load scripts from other origins.
 *
 *   const mozaik = await window.mozaikConnect();
 *   const result = await mozaik.datasets.query("gold", "revenue_by_month", { year: 2026 });
 *   // result = { columns: [{name, type}], rows: [[...]], rowCount, truncated, elapsedMs }
 *
 * The app runs in a sandboxed frame with no network access. Everything goes to the workspace over
 * a message channel and runs as the person viewing the app, limited to what the package declares
 * in `permissions`.
 *
 * Errors: a call that fails rejects with an Error carrying `code`, and the workspace also shows the
 * viewer a short notice naming the app. An app that shows its own errors connects with
 * `mozaikConnect({ handlesErrors: true })`; the workspace then stays quiet about failed calls. Either
 * way, an uncaught error or an unhandled rejection in the app is reported to the workspace, which
 * shows it the same way.
 *
 * Context: `mozaik.context` holds the viewer's locale and theme. When the viewer switches the
 * workspace theme or language while the app is open, the workspace sends the new context: the SDK
 * updates `mozaik.context` and calls the listeners registered with `mozaik.onContextChange`.
 *
 *   mozaik.onContextChange(function (context) {
 *     document.documentElement.dataset.theme = context.theme;
 *   });
 */
(function () {
  "use strict";
  var API_VERSION = 1;
  // Errors of failed calls not to report when left unhandled: the workspace already showed them, or
  // the viewer declined (their own choice, not a problem).
  var quiet = typeof WeakSet === "function" ? new WeakSet() : null;

  /** Tells the workspace about an error the app left unhandled; only its first line is sent. */
  function report(message) {
    if (typeof message !== "string" || !message) return;
    try {
      window.parent.postMessage({ type: "mozaik:error", message: message.split("\n")[0].slice(0, 500) }, "*");
    } catch (ignored) {
      // Nothing more to do: the error is still in the console.
    }
  }

  window.addEventListener("error", function (event) {
    report(event.message || (event.error && event.error.message));
  });
  window.addEventListener("unhandledrejection", function (event) {
    var reason = event.reason;
    if (reason && typeof reason === "object" && quiet && quiet.has(reason)) return;
    report(reason instanceof Error ? reason.message : typeof reason === "string" ? reason : "An operation of the app failed");
  });

  /** Connects to the workspace: (options?) with options { handlesErrors }. */
  window.mozaikConnect = function mozaikConnect(options) {
    var handlesErrors = !!(options && options.handlesErrors === true);
    return new Promise(function (resolve, reject) {
      var port = null;
      var counter = 0;
      var pending = {};
      var contextListeners = [];
      var mozaik = null;
      var timer = setTimeout(function () {
        reject(new Error("The workspace did not answer"));
      }, 10000);

      function call(method, params) {
        return new Promise(function (ok, fail) {
          var id = String(++counter);
          pending[id] = { ok: ok, fail: fail };
          port.postMessage({ id: id, method: method, params: params || {} });
        });
      }

      window.addEventListener("message", function onInit(event) {
        if (event.source !== window.parent) return;
        var data = event.data;
        if (!data || data.type !== "mozaik:init" || !event.ports || !event.ports[0]) return;
        window.removeEventListener("message", onInit);
        clearTimeout(timer);
        port = event.ports[0];
        port.onmessage = function (message) {
          var reply = message.data;
          // The workspace's context changed (theme or locale): no id, so older SDKs ignore it.
          if (reply && reply.type === "mozaik:context") {
            if (mozaik && reply.context && typeof reply.context === "object") {
              mozaik.context = reply.context;
              contextListeners.slice().forEach(function (listener) {
                try {
                  listener(reply.context);
                } catch (error) {
                  report(error instanceof Error ? error.message : String(error));
                }
              });
            }
            return;
          }
          var entry = reply && pending[reply.id];
          if (!entry) return;
          delete pending[reply.id];
          if (reply.ok) entry.ok(reply.result);
          else {
            var error = new Error(reply.error && reply.error.message);
            error.code = reply.error && reply.error.code;
            // The workspace shows a failed call itself unless the app handles its errors.
            if (quiet && (!handlesErrors || error.code === "cancelled")) quiet.add(error);
            entry.fail(error);
          }
        };
        mozaik = {
          apiVersion: data.apiVersion,
          app: data.app,
          context: data.context, // { locale, theme: "light" | "dark", viewer: { id, displayName } | null }
          /**
           * Calls listener(context) each time the workspace context changes while the app is open,
           * such as when the viewer switches the theme. Returns a function that stops it.
           */
          onContextChange: function (listener) {
            if (typeof listener !== "function") throw new TypeError("onContextChange takes a function");
            contextListeners.push(listener);
            return function () {
              contextListeners = contextListeners.filter(function (l) {
                return l !== listener;
              });
            };
          },
          datasets: {
            /** Runs a named query the package granted: (dataset, name, params?, rowLimit?). */
            query: function (dataset, name, params, rowLimit) {
              return call("datasets.query", { dataset: dataset, name: name, params: params, rowLimit: rowLimit });
            },
            /** The granted queries of a dataset with their declared parameters. */
            queries: function (dataset) {
              return call("datasets.queries", { dataset: dataset });
            },
          },
          /** Small per-user settings; needs `permissions.storage`. */
          storage: {
            get: function (key) {
              return call("storage.get", { key: key });
            },
            set: function (key, value) {
              return call("storage.set", { key: key, value: value });
            },
          },
          host: {
            /** Asks the workspace to size the frame (200 to 8000 px). */
            resize: function (height) {
              return call("host.resize", { height: height });
            },
            /** Opens a workspace location such as "/datasets", "/apps/other" or "/tasks/<id>". */
            navigate: function (to) {
              return call("host.navigate", { to: to });
            },
            /**
             * Offers the viewer a file to save; needs `permissions.downloads`. `content` is text, an
             * ArrayBuffer or typed array, or base64 with { encoding: "base64" }. The type follows the
             * name's extension: csv, json, txt, pdf, png, jpg or xlsx, at most 10 MB. It resolves
             * once the viewer saves it and rejects with code "cancelled" when they decline.
             */
            download: function (name, content, options) {
              var bytes = content && content.buffer instanceof ArrayBuffer && !(content instanceof ArrayBuffer)
                ? content.buffer.slice(content.byteOffset, content.byteOffset + content.byteLength)
                : content;
              return call("host.download", {
                name: name,
                content: bytes,
                encoding: options && options.encoding,
              });
            },
            /**
             * Offers the viewer to open an https address in a new tab; its origin must be listed in
             * `permissions.links`. Rejects with code "cancelled" when they decline.
             */
            openExternal: function (url) {
              return call("host.openExternal", { url: url });
            },
          },
          /** Services the package lists in `permissions.services`. */
          services: {
            /** The granted services the viewer may start, optionally in a space: (options?). */
            list: function (options) {
              return call("services.list", { space: options && options.space });
            },
            /**
             * Starts a service after the viewer confirms in the workspace: (key, input, options?)
             * with options { space, title, requestId }. Resolves to { runId, requestId }. Pass the
             * same requestId to retry safely: a start is made once per requestId.
             */
            start: function (key, input, options) {
              return call("services.start", {
                key: key,
                input: input,
                space: options && options.space,
                title: options && options.title,
                requestId: options && options.requestId,
              });
            },
            /** The state of a start: (runId). */
            run: function (runId) {
              return call("services.run", { runId: runId });
            },
          },
          /** Tasks of the task definitions the package lists in `permissions.tasks`. */
          tasks: {
            /** (definition, options?) with options { view: "mine" | "available" | "all" | "finished", limit }. */
            list: function (definition, options) {
              return call("tasks.list", {
                definition: definition,
                view: options && options.view,
                limit: options && options.limit,
              });
            },
            get: function (taskId) {
              return call("tasks.get", { taskId: taskId });
            },
            /**
             * Completes an open task whose `completable` is true: (taskId, outcome, options?) with
             * options { comment, input, formRevision }. The outcome is one of the task's outcomes.
             * A task with a `form` takes its input and the form's `revision` as it was read. Rejects
             * with code "conflict" when the task is no longer open or changed meanwhile.
             */
            complete: function (taskId, outcome, options) {
              return call("tasks.complete", {
                taskId: taskId,
                outcome: outcome,
                comment: options && options.comment,
                input: options && options.input,
                formRevision: options && options.formRevision,
              });
            },
            /**
             * Changes an open task of a definition the package lists in `permissions.taskUpdates`:
             * (taskId, changes, revision). changes holds any of { title, description, severity,
             * dueAt, assignee }; assignee is "me", { user }, { group } or { queue }. revision is the
             * task's `revision` as read. Rejects with code "conflict" when the task changed meanwhile:
             * read it again and show the viewer the current task before they change it again.
             */
            update: function (taskId, changes, revision) {
              return call("tasks.update", { taskId: taskId, changes: changes, revision: revision });
            },
          },
        };
        resolve(mozaik);
      });

      window.parent.postMessage({ type: "mozaik:hello", apiVersion: API_VERSION, handlesErrors: handlesErrors }, "*");
    });
  };
})();
