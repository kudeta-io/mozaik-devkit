/**
 * Types of the Mozaik app SDK (mozaik-app-sdk.js), bridge apiVersion 1.
 *
 * Compatibility: within apiVersion 1 the SDK only grows. New methods, new optional parameters and
 * new result fields can appear; nothing listed here is removed, renamed or changes meaning. A
 * change that would break an app gets apiVersion 2, and the workspace keeps serving 1 meanwhile.
 * Ignore result fields you do not know, and check that a method exists before relying on one
 * added after the app was written (an unknown method rejects with code "unsupported").
 *
 * Every call runs as the person viewing the app, limited to what the package declares in the
 * app's `permissions`. Calls reject with an {@link MozaikError}.
 */

export type MozaikErrorCode =
  | "invalid_request"
  | "unsupported"
  | "forbidden"
  | "not_found"
  | "conflict"
  | "rate_limited"
  | "too_large"
  | "cancelled"
  | "failed";

/** A rejected call: `code` is stable, `message` is for people and may change. */
export interface MozaikError extends Error {
  code: MozaikErrorCode;
}

export type JsonValue = null | boolean | number | string | JsonValue[] | { [key: string]: JsonValue };

export interface MozaikContext {
  locale: string;
  theme: "light" | "dark";
  /** The person viewing the app; null when the workspace could not tell. */
  viewer: { id: string; displayName: string | null } | null;
}

export interface QueryResult {
  columns: { name: string; type: string }[];
  rows: JsonValue[][];
  rowCount: number;
  truncated: boolean;
  elapsedMs: number;
}

export interface NamedQuery {
  dataset: string;
  name: string;
  params: {
    name: string;
    type: string;
    required: boolean | null;
    defaultValue: string | number | boolean | null;
  }[];
  rowLimit: number | null;
}

export interface Service {
  key: string;
  title: string;
  description: string;
  category: string;
  /** JSON Schema of the start input. */
  inputSchema: JsonValue;
  initialInput: JsonValue;
}

export type ServiceRunStatus =
  | "STARTING"
  | "RUNNING"
  | "WAITING_FOR_HUMAN_TASK"
  | "COMPLETED"
  | "FAILED"
  | "CANCELLED";

/** A start of a service. Accepting a start does not mean the work is done. */
export interface ServiceRun {
  id: string;
  service: string;
  title: string;
  status: ServiceRunStatus;
  message: string | null;
  createdAt: string;
  tasks: { id: string; title: string }[];
}

export interface TaskOutcome {
  key: string;
  label: string;
  requiresComment: boolean;
}

export interface Task {
  id: string;
  title: string;
  description: string | null;
  /** Key of the task definition. */
  definition: string;
  /** The platform's task status, such as OPEN, CLAIMED, IN_PROGRESS or COMPLETED. */
  status: string;
  /** id is the user id, or the group, queue or agent key; null when unassigned. */
  assignee: { type: "user" | "group" | "queue" | "agent" | "unassigned"; id: string | null; mine: boolean };
  /** info, success, warning or danger: how the workspace marks the task. */
  severity: string;
  /** The business object the task is about. */
  object: { type: string; id: string; label: string } | null;
  createdAt: string | null;
  updatedAt: string | null;
  dueAt: string | null;
  outcomes: TaskOutcome[];
  /**
   * Whether an app may complete it. A task a case or another engine owns is completed in its own
   * screen: open it with host.navigate("/tasks/" + id).
   */
  completable: boolean;
  /** The form completing the task takes, or null. Pass input and this revision to complete. */
  form: { schema: JsonValue; input: JsonValue; revision: number } | null;
  /** The version read: tasks.update takes it back. */
  revision: string | null;
}

/** What tasks.update changes; fields left out stay as they are. */
export interface TaskChanges {
  title?: string;
  description?: string | null;
  severity?: "info" | "success" | "warning" | "danger";
  /** An ISO date-time, or null to clear it. A due date a workflow or SLA sets cannot change. */
  dueAt?: string | null;
  /** "me" assigns the viewer. Reassigning needs the viewer's own right to reassign the task. */
  assignee?: "me" | { user: string } | { group: string } | { queue: string };
}

export interface Mozaik {
  apiVersion: 1;
  app: { key: string; title: string };
  /** The context as it is now: replaced when the workspace sends a change. */
  context: MozaikContext;
  /**
   * Calls the listener with the new context each time it changes while the app is open, such as
   * when the viewer switches the workspace theme. Returns a function that removes the listener.
   * Added within apiVersion 1: an app with an older copy of the SDK keeps the context it opened with.
   */
  onContextChange(listener: (context: MozaikContext) => void): () => void;

  datasets: {
    /** Runs a named query granted in `permissions.datasets`. rowLimit is 1 to 10000. */
    query(
      dataset: string,
      name: string,
      params?: Record<string, string | number | boolean | null>,
      rowLimit?: number,
    ): Promise<QueryResult>;
    /** The granted queries of a dataset with their declared parameters. */
    queries(dataset: string): Promise<NamedQuery[]>;
  };

  /** Small per-user settings; needs `permissions.storage`. */
  storage: {
    get(key: string): Promise<JsonValue>;
    set(key: string, value: JsonValue): Promise<null>;
  };

  host: {
    /** Sizes the frame, 200 to 8000 px. */
    resize(height: number): Promise<null>;
    /** Opens a workspace location such as "/datasets", "/apps/other" or "/tasks/<id>". */
    navigate(to: string): Promise<null>;
    /**
     * Offers the viewer a file to save; needs `permissions.downloads`. csv, json, txt, pdf, png,
     * jpg or xlsx, at most 10 MB. Rejects with "cancelled" when the viewer declines.
     */
    download(
      name: string,
      content: string | ArrayBuffer | ArrayBufferView,
      options?: { encoding?: "text" | "base64" },
    ): Promise<null>;
    /**
     * Offers to open an https address in a new tab; its origin must be in `permissions.links`.
     * Rejects with "cancelled" when the viewer declines.
     */
    openExternal(url: string): Promise<null>;
  };

  /** Services granted in `permissions.services`. */
  services: {
    /** The granted services the viewer may start, in a space when its key is given. */
    list(options?: { space?: string }): Promise<Service[]>;
    /**
     * Starts a service after the viewer confirms in the workspace ("cancelled" when they
     * decline). A start is made once per requestId: pass the same one to retry safely.
     */
    start(
      key: string,
      input: JsonValue,
      options?: { space?: string; title?: string; requestId?: string },
    ): Promise<{ runId: string; requestId: string }>;
    run(runId: string): Promise<ServiceRun>;
  };

  /** Tasks of the task definitions granted in `permissions.tasks`. */
  tasks: {
    /**
     * "mine" (the default) is assigned to or claimed by the viewer. "mine", "available" and "all"
     * list open tasks, "finished" the completed, rejected and cancelled ones; limit is 1 to 200.
     */
    list(definition: string, options?: { view?: "mine" | "available" | "all" | "finished"; limit?: number }): Promise<Task[]>;
    get(taskId: string): Promise<Task>;
    /**
     * Completes a completable task with one of its outcomes (null when it declares none). A task
     * with a form takes `input` and the `formRevision` it was read with. Rejects with "conflict"
     * when the task is no longer open or its form changed meanwhile.
     */
    complete(
      taskId: string,
      outcome: string | null,
      options?: { comment?: string; input?: { [key: string]: JsonValue }; formRevision?: number },
    ): Promise<Task>;
    /**
     * Changes an open task of a definition granted in `permissions.taskUpdates`, against the
     * `revision` it was read with. Rejects with "conflict" when it changed meanwhile or is closed,
     * and with "forbidden" when the viewer may not reassign it. The result carries the new revision.
     */
    update(taskId: string, changes: TaskChanges, revision: string): Promise<Task>;
  };
}

declare global {
  interface Window {
    /**
     * Connects to the workspace. A failed call rejects and the workspace also shows the viewer a
     * short notice; with `handlesErrors: true` the app shows its own and the workspace stays quiet
     * about failed calls. Uncaught errors and unhandled rejections are always reported.
     */
    mozaikConnect(options?: { handlesErrors?: boolean }): Promise<Mozaik>;
  }
}
