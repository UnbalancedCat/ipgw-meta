import { type AppView } from "./useApplication";
import { OverviewPage } from "../pages/OverviewPage";
import { ProfilesPage } from "../pages/ProfilesPage";
import { SessionsPage } from "../pages/SessionsPage";
import { AccountPage } from "../pages/AccountPage";
import { NetworkPage } from "../pages/NetworkPage";
import { ReconnectPage } from "../pages/ReconnectPage";
import { LogsPage } from "../pages/LogsPage";
import { SettingsPage } from "../pages/SettingsPage";
import { AboutPage } from "../pages/AboutPage";

export function ActivePage({ app }: { app: AppView }) {
  switch (app.tab) {
    case "overview":
      return <OverviewPage app={app} />;
    case "profiles":
      return app.profileLoad === "ready" ? <ProfilesPage app={app} /> : null;
    case "sessions":
      return <SessionsPage app={app} />;
    case "account":
      return <AccountPage app={app} />;
    case "network":
      return <NetworkPage app={app} />;
    case "reconnect":
      return <ReconnectPage app={app} />;
    case "logs":
      return <LogsPage app={app} />;
    case "settings":
      return <SettingsPage app={app} />;
    case "about":
      return <AboutPage app={app} />;
  }
}
