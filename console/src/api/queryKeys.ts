export const queryKeys = {
  bootstrap: ["bootstrap"] as const,
  tasks: ["tasks"] as const,
  task: (id: string) => ["tasks", id] as const,
  events: (id: string) => ["tasks", id, "events"] as const,
};

