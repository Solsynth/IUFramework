import { signal, Box, Column, Row, Text } from "iuf";
import {
  AppMark,
  BrandLockup,
  Button,
  Chip,
  EmptyState,
  Frame,
  HScroll,
  IconButton,
  IconTile,
  Markdown,
  NavRail,
  Note,
  PillButton,
  ScrollView,
  UserAvatar,
} from "iui";

const pages = [
  { key: "overview", label: "Overview", icon: "grid" },
  { key: "blueprint", label: "Blueprint", icon: "sliders" },
  { key: "about", label: "About", icon: "compass" },
];

const highlights = [
  { key: "native", icon: "plug", tone: "primary", title: "Native by IUF" },
  { key: "tokens", icon: "highlight", tone: "success", title: "Design tokens" },
  { key: "reactive", icon: "refresh", tone: "info", title: "Signals drive updates" },
];

function Card(props: { title: string; children?: unknown }) {
  return (
    <Box style={{ background: "cardBg", borderRadius: 18, padding: 18, gap: 12, width: "fill" }}>
      <Text style={{ fontSize: 15, fontWeight: 600, color: "baseContent" }}>{props.title}</Text>
      {props.children}
    </Box>
  );
}

export function App() {
  const page = signal("overview");
  const count = signal(0);
  const starred = signal(false);

  const navItems = () =>
    pages.map((p) => ({
      key: p.key,
      label: p.label,
      icon: p.icon,
      active: page() === p.key,
    }));

  const selectPage = (e: { key: string }) => page.set(e.key);

  return (
    <Frame
      title="IslandUI × TSX"
      rail={() => (
        <NavRail
          items={navItems()}
          onSelect={selectPage}
          footer={() => (
            <Column style={{ alignItems: "center", gap: 8 }}>
              <AppMark name="Solar Network" size={30} />
              <UserAvatar name="Ada Lovelace" size="sm" />
            </Column>
          )}
        />
      )}
      content={() => (
        <ScrollView
          extent={28}
          color="base100"
          style={{ width: "fill", height: "fill", background: "base100" }}
        >
          <Column style={{ padding: 26, gap: 18, alignItems: "start" }}>
            <Row
              style={{
                width: "fill",
                alignItems: "center",
                justifyContent: "space-between",
                gap: 12,
              }}
            >
              <BrandLockup name="Solar Network" tagline="console" icon="compass" />
              <Row style={{ alignItems: "center", gap: 8 }}>
                <Chip label="TSX" />
                <Chip label="IslandUI" />
                <IconButton
                  label="Star"
                  icon={starred() ? "check" : "boost"}
                  variant="ghost"
                  onClick={() => starred.set(!starred())}
                />
              </Row>
            </Row>

            <If when={page() === "overview"}>
              <Column style={{ width: "fill", gap: 16, alignItems: "start" }}>
                <Note
                  tone={starred() ? "success" : "info"}
                  text={
                    starred()
                      ? "Starred with a blueprint IconButton"
                      : "A console written in JSX, drawn by IUF's native UI"
                  }
                />
                <Row style={{ gap: 10, alignItems: "center" }}>
                  <Button variant="primary" onClick={() => count.set(count() + 1)}>
                    {"Pressed " + count()}
                  </Button>
                  <Button variant="outline" disabled={count() === 0} onClick={() => count.set(0)}>
                    Reset
                  </Button>
                  <PillButton
                    label="Pill action"
                    icon="party"
                    onClick={() => count.update((n: number) => n + 10)}
                  />
                </Row>

                <HScroll extent={18} gap={12} paddingX={2} paddingY={4}>
                  <Each of={highlights} key={(item) => item.key}>
                    {(item) => (
                      <Box
                        style={{
                          minWidth: 190,
                          background: "cardBg",
                          borderRadius: 16,
                          padding: 16,
                          gap: 10,
                        }}
                      >
                        <IconTile icon={item.icon} tone={item.tone} />
                        <Text style={{ fontWeight: 600, color: "baseContent" }}>{item.title}</Text>
                      </Box>
                    )}
                  </Each>
                </HScroll>
              </Column>
            </If>

            <If when={page() === "blueprint"}>
              <Column style={{ width: "fill", gap: 16, alignItems: "start" }}>
                <Card title="Blueprint components from JSX">
                  <Row style={{ gap: 8, wrap: true }}>
                    <Chip label={"Clicks: " + count()} />
                    <Chip label={starred() ? "Starred" : "Not starred"} />
                  </Row>
                  <Markdown
                    content={
                      "**IslandUI blueprint** in TSX: `Frame`, `NavRail`, `Note`, `IconButton`, `Markdown` and more, rendered over IUF's `ui` elements with `iui` color tokens."
                    }
                    fontSize={14}
                  />
                </Card>
                <EmptyState
                  icon="tools"
                  title="Nothing else yet"
                  body="Pick another page in the rail."
                  actionLabel="Back to overview"
                  onAction={() => page.set("overview")}
                />
              </Column>
            </If>

            <If when={page() === "about"}>
              <Card title="About this example">
                <Text style={{ color: "dim", lineHeight: 1.5 }}>
                  {
                    "The window's whole interface is TSX compiled with IUF's bundler and mounted with the JSX dialect. The iui module comes from blueprints/iui/tsx, so the blueprint's buttons, notes, avatars, rail and markdown render as native IUF elements."
                  }
                </Text>
                <Row style={{ gap: 8, alignItems: "center" }}>
                  <UserAvatar name="Ada Lovelace" size="md" />
                  <AppMark name="Solar Network" shape="round" size={32} />
                  <Text>{"Count is " + count()}</Text>
                </Row>
              </Card>
            </If>
          </Column>
        </ScrollView>
      )}
    />
  );
}
