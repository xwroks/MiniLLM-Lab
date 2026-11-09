import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { ConsoleApi, readSessionToken } from "@/api/http";
import { queryKeys } from "@/api/queryKeys";
import type { TaskAction } from "@/api/types";

export const consoleApi = new ConsoleApi(readSessionToken());

export function useTasks() {
  return useQuery({
    queryKey: queryKeys.tasks,
    queryFn: () => consoleApi.listTasks(),
    refetchInterval: 2_000,
  });
}

export function useTaskAction() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: ({ id, action }: { id: string; action: TaskAction }) =>
      consoleApi.act(id, action),
    onSuccess: (task) => {
      client.setQueryData(queryKeys.task(task.id), task);
      void client.invalidateQueries({ queryKey: queryKeys.tasks });
    },
  });
}

export function useTaskEvents(id: string, enabled = true) {
  return useQuery({
    queryKey: queryKeys.events(id),
    queryFn: () => consoleApi.events(id, 0, 5000),
    enabled: enabled && Boolean(id),
    refetchInterval: enabled ? 2_000 : false,
  });
}

