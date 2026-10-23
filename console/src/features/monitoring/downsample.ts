export interface MetricPoint { x: number; y: number | null }

export function downsampleLttb<T extends MetricPoint>(data: T[], threshold: number): T[] {
  if (threshold >= data.length || threshold <= 0) return data.slice();
  if (threshold === 1) return [data[data.length - 1]];
  if (threshold === 2) return [data[0], data[data.length - 1]];
  const sampled: T[] = [data[0]];
  const every = (data.length - 2) / (threshold - 2);
  let anchor = 0;
  for (let bucket = 0; bucket < threshold - 2; bucket += 1) {
    const avgStart = Math.floor((bucket + 1) * every) + 1;
    const avgEnd = Math.min(Math.floor((bucket + 2) * every) + 1, data.length);
    let avgX = 0; let avgY = 0; let avgCount = 0;
    for (let index = avgStart; index < avgEnd; index += 1) {
      if (data[index].y === null) continue;
      avgX += data[index].x; avgY += data[index].y as number; avgCount += 1;
    }
    if (!avgCount) { avgX = data[Math.min(avgStart, data.length - 1)].x; avgY = 0; avgCount = 1; }
    avgX /= avgCount; avgY /= avgCount;
    const rangeStart = Math.floor(bucket * every) + 1;
    const rangeEnd = Math.min(Math.floor((bucket + 1) * every) + 1, data.length - 1);
    const pointA = data[anchor];
    let maxArea = -1; let selected = rangeStart;
    for (let index = rangeStart; index < rangeEnd; index += 1) {
      const ay = pointA.y ?? 0; const by = data[index].y ?? ay;
      const area = Math.abs((pointA.x - avgX) * (by - ay) - (pointA.x - data[index].x) * (avgY - ay));
      if (area > maxArea) { maxArea = area; selected = index; }
    }
    sampled.push(data[selected]); anchor = selected;
  }
  sampled.push(data[data.length - 1]);
  return sampled;
}
