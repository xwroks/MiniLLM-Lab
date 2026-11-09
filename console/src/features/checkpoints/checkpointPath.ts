import type { Artifact } from "@/api/types";

/**
 * 控制台选择 checkpoint 时必须回传相对 checkpoints/ 的路径，而不是 basename。
 * 否则 `checkpoints/pretrain_state/latest.pth` 会被后端解析成
 * `checkpoints/latest.pth`，任务直接失败，且多个同名文件无法区分。
 */
export function checkpointPath(item: Artifact): string {
  return item.relative_path ?? item.name;
}
