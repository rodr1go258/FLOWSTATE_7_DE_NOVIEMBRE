import { describe, it, expect } from "vitest";
import {
  addExplicitLink,
  getActivityStats,
  getBacklinks,
  getGoal,
  getGraph,
  getMe,
  getTeam,
  getUser,
  getWeekActivity,
  googleAuth,
  joinTeam,
  listGoals,
  listNotes,
  listTasks,
  listNotifications,
  listTeams,
  markNotificationsRead,
  mockRefresh,
  shareNoteToTeam,
  updateGoal,
  updateProfile,
  createNote,
  createGoal,
  createTask,
  updateTask,
  deleteTask,
  deleteGoal,
} from "../lib/api/mock/api";

const stamp = Date.now();

describe("mock profile", () => {
  it("updates profile fields and exposes the user through getMe", () => {
    const updated = updateProfile("user-sofia", {
      name: `Sofia ${stamp}`,
      handle: `sofia-${stamp}`,
    });
    expect(updated.name).toBe(`Sofia ${stamp}`);
    expect(updated.handle).toBe(`sofia-${stamp}`);
    expect(getMe("user-sofia")?.name).toBe(`Sofia ${stamp}`);
    expect(getMe("no-existe")).toBeNull();
    expect(getUser("user-marcus")?.email).toBe("marcus@flowstate.app");
  });

  it("throws when updating an unknown profile", () => {
    expect(() => updateProfile("fantasma", { name: "x" })).toThrow("user_not_found");
  });

  it("creates a google user from an id token and reuses it on the next login", () => {
    const token = `tok-${stamp}-abcdef`;
    const first = googleAuth({ id_token: token });
    const second = googleAuth({ id_token: token });
    expect(first.user.email).toBe(token.slice(0, 8) + "@google.mock");
    expect(second.user.id).toBe(first.user.id);
    expect(first.tokens?.access_token).toContain("mock-access-");
  });

  it("returns fresh mock tokens on refresh", () => {
    const a = mockRefresh("refresh");
    const b = mockRefresh("refresh");
    expect(a.access_token).not.toBe(b.access_token);
    expect(a.expires_in).toBe(3600);
  });
});

describe("mock notes visibility and search", () => {
  it("returns author notes and public notes but not other private notes", () => {
    const otherNote = createNote("user-marcus", {
      title: `Privada marcus ${stamp}`,
      content: "secreta",
    });
    const mine = listNotes("user-sofia");
    expect(mine.some((n) => n.id === otherNote.id)).toBe(false);

    const published = createNote("user-marcus", {
      title: `Pública marcus ${stamp}`,
      content: "visible",
      is_public: true,
    });
    expect(listNotes("user-sofia").some((n) => n.id === published.id)).toBe(true);
  });

  it("filters notes by query text and tag", () => {
    const tag = `etiqueta-${stamp}`;
    createNote("user-sofia", {
      title: `Busqueda unica ${stamp}`,
      content: "cuerpo con palabra clave",
      tags: [tag],
    });
    const byQuery = listNotes("user-sofia", { q: `Busqueda unica ${stamp}` });
    expect(byQuery).toHaveLength(1);
    const byTag = listNotes("user-sofia", { tag });
    expect(byTag).toHaveLength(1);
    expect(byTag[0].tags).toContain(tag);
  });

  it("registers explicit links once and resolves backlinks", () => {
    const source = createNote("user-sofia", {
      title: `Fuente ${stamp}`,
      content: "sin enlaces",
    });
    const target = createNote("user-sofia", {
      title: `Destino ${stamp}`,
      content: "destino",
    });
    const link = addExplicitLink(source.id, `Destino ${stamp}`);
    expect(link?.target_note_id).toBe(target.id);
    const again = addExplicitLink(source.id, `Destino ${stamp}`);
    expect(again?.id).toBe(link?.id);
    expect(getBacklinks(`destino ${stamp}`).some((l) => l.source_note_id === source.id)).toBe(true);
  });

  it("shares a note with a team only once", () => {
    const note = createNote("user-sofia", { title: `Compartida ${stamp}`, content: "x" });
    shareNoteToTeam(note.id, "team-demo");
    shareNoteToTeam(note.id, "team-demo");
    expect(note.shared_with.filter((id) => id === "team-demo")).toHaveLength(1);
  });
});

describe("mock goals extra", () => {
  it("updates goal fields and reads them back", () => {
    const goal = createGoal("user-sofia", {
      title: `Meta editable ${stamp}`,
      target: 3,
      unit: "pasos",
    });
    const updated = updateGoal(goal.id, {
      title: `Meta editada ${stamp}`,
      target: 8,
      description: "nueva",
    });
    expect(updated.title).toBe(`Meta editada ${stamp}`);
    expect(getGoal(goal.id)?.target).toBe(8);
    expect(getGoal("no-existe")).toBeNull();
    deleteGoal(goal.id);
  });

  it("throws when editing a missing goal", () => {
    expect(() => updateGoal("no-existe", { title: "x" })).toThrow("goal_not_found");
  });

  it("lists only the goals that belong to the user", () => {
    const goal = createGoal("user-marcus", {
      title: `Meta marcus ${stamp}`,
      target: 2,
      unit: "x",
    });
    expect(listGoals("user-sofia").some((g) => g.id === goal.id)).toBe(false);
    expect(listGoals("user-marcus").some((g) => g.id === goal.id)).toBe(true);
    deleteGoal(goal.id);
  });
});

describe("mock tasks extra", () => {
  it("filters tasks by status and deletes them", () => {
    const pending = createTask("user-sofia", { title: `Pendiente ${stamp}` });
    const done = createTask("user-sofia", { title: `Hecha ${stamp}` });
    updateTask(done.id, { status: "done" });
    expect(listTasks("user-sofia", { status: "done" }).some((t) => t.id === done.id)).toBe(true);
    deleteTask(pending.id);
    expect(listTasks("user-sofia").some((t) => t.id === pending.id)).toBe(false);
    deleteTask(done.id);
  });

  it("throws when updating an unknown task", () => {
    expect(() => updateTask("no-existe", { status: "done" })).toThrow("task_not_found");
  });
});

describe("mock teams and graph", () => {
  it("joins a user to a team idempotently and rejects an unknown team", () => {
    const first = joinTeam("team-demo", "user-sofia", "token");
    const second = joinTeam("team-demo", "user-sofia", "token");
    expect(second.id).toBe(first.id);
    expect(() => joinTeam("no-existe", "user-sofia", "token")).toThrow("team_not_found");
  });

  it("lists teams for their members", () => {
    const teams = listTeams("user-sofia");
    expect(teams.some((t) => t.id === "team-demo")).toBe(true);
    expect(listTeams("user-sin-equipo")).toHaveLength(0);
    expect(getTeam("team-demo")?.name).toBe("Equipo Demo");
    expect(getTeam("no-existe")).toBeNull();
  });

  it("builds a graph with note and goal nodes and link edges", () => {
    const graph = getGraph("user-sofia");
    expect(graph.nodes.some((n) => n.type === "note")).toBe(true);
    expect(graph.nodes.some((n) => n.type === "goal")).toBe(true);
    expect(graph.edges.length).toBeGreaterThan(0);
    expect(graph.edges.every((e) => e.source && e.target)).toBe(true);
  });
});

describe("mock notifications and activity", () => {
  it("marks every notification as read", () => {
    markNotificationsRead();
    expect(listNotifications("user-sofia").every((n) => n.read)).toBe(true);
  });

  it("returns a seven day activity window ending today", () => {
    const week = getWeekActivity();
    expect(week).toHaveLength(7);
    expect(week[6].date).toBe(new Date().toISOString().slice(0, 10));
  });

  it("reports aggregate activity stats for the user", () => {
    const stats = getActivityStats("user-sofia");
    expect(stats.tasksTotal).toBeGreaterThanOrEqual(stats.tasksDone);
    expect(stats.goalsCompleted).toBeGreaterThanOrEqual(0);
    expect(stats.streak).toBeGreaterThanOrEqual(0);
  });
});
