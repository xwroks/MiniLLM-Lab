import React from "react";
import { createRoot } from "react-dom/client";

import { App } from "@/app/App";
import { AppProviders } from "@/app/providers";
import { readLocale, translate } from "@/i18n";
import "@/theme/tokens.css";

const root = document.getElementById("root");
if (!root) throw new Error(translate(readLocale(), "boot.missingRoot"));

createRoot(root).render(
  <React.StrictMode>
    <AppProviders>
      <App />
    </AppProviders>
  </React.StrictMode>,
);
