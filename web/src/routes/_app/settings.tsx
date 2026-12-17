import { createFileRoute, Link } from "@tanstack/react-router";
import { PageHeader } from "@/components/common";
import { ImportLogCard } from "@/components/import-log";
import { Message } from "@/components/message";
import { AgentAccessCard } from "@/components/settings-agents";
import { FolderCard, ReaderCard } from "@/components/settings-integrations";
import { EmployerCard, ProfileCard } from "@/components/settings-profile";
import { AuditCard, SecurityCard } from "@/components/settings-security";
import { errorText } from "@/lib/api";
import { m } from "@/paraglide/messages";

const sections = {
  profile: {
    label: m.settings_section_profile,
    Content: () => (
      <>
        <EmployerCard />
        <ProfileCard />
      </>
    ),
  },
  security: {
    label: m.settings_section_security,
    Content: () => (
      <>
        <SecurityCard />
        <AgentAccessCard />
        <AuditCard />
      </>
    ),
  },
  integrations: {
    label: m.settings_section_integrations,
    Content: () => (
      <>
        <ReaderCard />
        <FolderCard />
      </>
    ),
  },
  imports: { label: m.settings_section_imports, Content: ImportLogCard },
};

type Section = keyof typeof sections;
type Search = { section?: Section; welcome?: boolean; linked?: boolean; error?: string };

const sectionKeys = Object.keys(sections) as Section[];

export const Route = createFileRoute("/_app/settings")({
  validateSearch: (s: Record<string, unknown>): Search => ({
    section: sectionKeys.find((key) => key === s.section),
    welcome: s.welcome === true || s.welcome === "true" ? true : undefined,
    // The server redirects with linked=1; the router validates its own linked=true again.
    linked: s.linked === 1 || s.linked === true ? true : undefined,
    error: typeof s.error === "string" ? s.error : undefined,
  }),
  component: Settings,
});

function Settings() {
  const { section, welcome, linked, error } = Route.useSearch();
  const oidcResult = linked || error;
  const active = section ?? (oidcResult ? "security" : "profile");
  const { Content } = sections[active];
  return (
    <>
      <PageHeader title={m.nav_settings()} />
      <nav
        aria-label={m.settings_sections()}
        className="mb-4 flex overflow-x-auto sm:gap-1 border-b [scrollbar-width:none]"
      >
        {sectionKeys.map((key) => (
          <Link
            key={key}
            to="/settings"
            search={{ section: key }}
            aria-current={key === active ? "page" : undefined}
            className="flex h-10 shrink-0 items-center border-b-2 border-transparent px-2 sm:px-3 text-sm font-medium text-muted-foreground outline-none hover:text-foreground focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-ring/50 aria-[current=page]:border-primary aria-[current=page]:text-foreground"
          >
            {sections[key].label()}
          </Link>
        ))}
      </nav>
      <div className="grid gap-4">
        {welcome ? <Message title={m.welcome_title()}>{m.welcome_text()}</Message> : null}
        {linked ? <Message title={m.oidc_linked()} /> : null}
        {error ? <Message variant="error">{errorText({ code: error })}</Message> : null}
        <Content />
      </div>
    </>
  );
}
