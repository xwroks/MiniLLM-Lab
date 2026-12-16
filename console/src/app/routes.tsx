import { lazy, Suspense } from "react";
import { Route, Routes } from "react-router-dom";

import { NAV_ITEMS } from "@/components/layout/AppShell";
import { useI18n } from "@/i18n";

const DashboardPage = lazy(() => import("@/features/dashboard/DashboardPage").then((module) => ({ default: module.DashboardPage })));
const TaskListPage = lazy(() => import("@/features/tasks/TaskListPage").then((module) => ({ default: module.TaskListPage })));
const ConfigPage = lazy(() => import("@/features/config/ConfigPage").then((module) => ({ default: module.ConfigPage })));
const DataPage = lazy(() => import("@/features/data/DataPage").then((module) => ({ default: module.DataPage })));
const TrainingPage = lazy(() => import("@/features/training/TrainingPage").then((module) => ({ default: module.TrainingPage })));
const CheckpointPage = lazy(() => import("@/features/checkpoints/CheckpointPage").then((module) => ({ default: module.CheckpointPage })));
const EvaluationPage = lazy(() => import("@/features/evaluation/EvaluationPage").then((module) => ({ default: module.EvaluationPage })));
const PlaygroundPage = lazy(() => import("@/features/playground/PlaygroundPage").then((module) => ({ default: module.PlaygroundPage })));
const ServicePage = lazy(() => import("@/features/services/ServicePage").then((module) => ({ default: module.ServicePage })));
const BenchmarkPage = lazy(() => import("@/features/benchmark/BenchmarkPage").then((module) => ({ default: module.BenchmarkPage })));
const SystemMonitorPage = lazy(() => import("@/features/monitoring/SystemMonitorPage").then((module) => ({ default: module.SystemMonitorPage })));
const AlertsPage = lazy(() => import("@/features/alerts/AlertsPage").then((module) => ({ default: module.AlertsPage })));
const PlaceholderPage = lazy(() => import("@/features/placeholder/PlaceholderPage").then((module) => ({ default: module.PlaceholderPage })));

export function AppRoutes() {
  const { t } = useI18n();
  return (
    <Suspense fallback={<p role="status">{t("routes.loading")}</p>}><Routes>
      <Route path="/" element={<DashboardPage />} />
      <Route path="/tasks" element={<TaskListPage />} />
      <Route path="/config" element={<ConfigPage />} />
      <Route path="/data" element={<DataPage />} />
      <Route path="/training" element={<TrainingPage />} />
      <Route path="/checkpoints" element={<CheckpointPage />} />
      <Route path="/evaluation" element={<EvaluationPage />} />
      <Route path="/playground" element={<PlaygroundPage />} />
      <Route path="/services" element={<ServicePage />} />
      <Route path="/benchmark" element={<BenchmarkPage />} />
      <Route path="/monitoring" element={<SystemMonitorPage />} />
      <Route path="/alerts" element={<AlertsPage />} />
      {NAV_ITEMS.filter(([, path]) => !["/", "/tasks", "/config", "/data", "/training", "/checkpoints", "/evaluation", "/playground", "/services", "/benchmark", "/monitoring", "/alerts"].includes(path)).map(([key, path]) => (
        <Route key={path} path={path} element={<PlaceholderPage title={t(key)} />} />
      ))}
    </Routes></Suspense>
  );
}
