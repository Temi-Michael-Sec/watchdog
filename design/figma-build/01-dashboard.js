// Watchdog — Figma build step 1 of 3
// Applies the pending component fixes, then assembles the Dashboard screen.
// Target file: TFaM0Jh81177qWjKUO6LBa   Target frame: 2008:59

await Promise.all([
  figma.loadFontAsync({ family: "Inter", style: "Regular" }),
  figma.loadFontAsync({ family: "Inter", style: "Medium" }),
  figma.loadFontAsync({ family: "Inter", style: "Semi Bold" }),
  figma.loadFontAsync({ family: "Geist Mono", style: "Regular" }),
  figma.loadFontAsync({ family: "Geist Mono", style: "Medium" }),
  figma.loadFontAsync({ family: "Geist Mono", style: "SemiBold" }),
]);

const V = (k) => figma.variables.importVariableByKeyAsync(k);
const [
  bgDefault, bgSecondary, bgTertiary, borderDefault, borderSecondary,
  textDefault, textSecondary, textTertiary, radius200,
] = await Promise.all([
  V("a4865545b526a5b3399a512667f40c9efe0c2fc4"),
  V("34f184ba91e9ebb52258b767a603f5c2c97956a2"),
  V("3fe6117980bb52e96ac3ed63a40765746e689874"),
  V("395870afebb3397e858358930ffdd69a5ec0f73d"),
  V("b146978dd976855f9098c55f47eaf146f5631994"),
  V("cf92d4e8c6a5a5ed82f024d47d11c21d5162ac3c"),
  V("3184ed9d395b6588f571919557ce051337792211"),
  V("f473990ee342226b34daedc73ed5d4491a678dbe"),
  V("9e82491aff6fe809fe71856da5612db502221455"),
]);

const buttonSet = await figma.importComponentSetByKeyAsync(
  "cc8b558dc7d9684011b6b99ce8e6509399bc836b"
);

const paint = (v) =>
  figma.variables.setBoundVariableForPaint(
    { type: "SOLID", color: { r: 0, g: 0, b: 0 } }, "color", v
  );

const text = (chars, o) => {
  const t = figma.createText();
  // Geist Mono is the app font throughout, not just for figures — see
  // design/tokens.md. Its weight names carry no space: "SemiBold".
  t.fontName = { family: "Geist Mono", style: o.style.replace(/\s+/g, "") };
  t.characters = chars;
  t.fontSize = o.size;
  t.lineHeight = { unit: "PIXELS", value: Math.round(o.size * 1.4) };
  t.fills = [paint(o.color)];
  if (o.name) t.name = o.name;
  return t;
};

const button = (labelText, variant) => {
  const v = buttonSet.children.find(
    (c) => c.name === "Variant=" + variant + ", State=Default, Size=Medium"
  ) || buttonSet.defaultVariant;
  const inst = v.createInstance();
  inst.setProperties({
    "Label#2:0": labelText,
    "Has Icon Start#4:128": false,
    "Has Icon End#4:64": false,
  });
  return inst;
};

const createdNodeIds = [];
const mutatedNodeIds = [];

// ---------- pending fixes ----------
const rowComponent = await figma.getNodeByIdAsync("2012:143");
// Resolve the full list before mutating — toggling "Removable" deletes the
// tag's nested close-icon instance and invalidates same-traversal handles.
rowComponent
  .findAllWithCriteria({ types: ["INSTANCE"] })
  .filter((i) => i.name === "CertTag" || i.name === "GradeTag")
  .forEach((inst) => {
    inst.setProperties({ "Removable#147:0": false });
    mutatedNodeIds.push(inst.id);
  });

const sidebarComponent = await figma.getNodeByIdAsync("2009:82");
sidebarComponent.findOne((n) => n.name === "Nav").children.slice().forEach((inst) => {
  inst.primaryAxisAlignItems = "MIN";
  inst.paddingLeft = 12;
  mutatedNodeIds.push(inst.id);
});

// Retype the components already built in Inter. Text owned by a Simple Design
// System instance is left alone — that belongs to the library, not to us.
const insideInstance = (node, root) => {
  let parent = node.parent;
  while (parent && parent.id !== root.id) {
    if (parent.type === "INSTANCE") return true;
    parent = parent.parent;
  }
  return false;
};

const tileComponentForRetype = await figma.getNodeByIdAsync("2012:139");
for (const root of [sidebarComponent, tileComponentForRetype, rowComponent]) {
  for (const t of root.findAllWithCriteria({ types: ["TEXT"] })) {
    if (insideInstance(t, root)) continue;
    t.fontName = { family: "Geist Mono", style: t.fontName.style.replace(/\s+/g, "") };
    mutatedNodeIds.push(t.id);
  }
}

const allFrames = await Promise.all(
  ["2008:58", "2008:59", "2008:60", "2008:61", "2008:62"].map((id) =>
    figma.getNodeByIdAsync(id)
  )
);
allFrames.forEach((f) => {
  f.placeholder = false;
  mutatedNodeIds.push(f.id);
});

// ---------- dashboard ----------
const screen = await figma.getNodeByIdAsync("2008:59");

const sidebar = sidebarComponent.createInstance();
screen.appendChild(sidebar);
sidebar.layoutSizingVertical = "FILL";

const main = figma.createAutoLayout("VERTICAL", { name: "Main", itemSpacing: 24 });
main.paddingTop = 32;
main.paddingBottom = 32;
main.paddingLeft = 32;
main.paddingRight = 32;
main.fills = [paint(bgSecondary)];
screen.appendChild(main);
main.layoutSizingHorizontal = "FILL";
main.layoutSizingVertical = "FILL";

// Top bar
const topbar = figma.createAutoLayout("HORIZONTAL", { name: "Top Bar" });
topbar.fills = [];
topbar.counterAxisAlignItems = "CENTER";
topbar.primaryAxisAlignItems = "SPACE_BETWEEN";
main.appendChild(topbar);
topbar.layoutSizingHorizontal = "FILL";

const heading = figma.createAutoLayout("VERTICAL", { name: "Heading", itemSpacing: 2 });
heading.fills = [];
topbar.appendChild(heading);
heading.appendChild(text("Domains", { size: 24, style: "Semi Bold", color: textDefault }));
heading.appendChild(
  text("6 monitored · last full scan 25 minutes ago", {
    size: 13, style: "Regular", color: textSecondary,
  })
);

const actions = figma.createAutoLayout("HORIZONTAL", { name: "Actions", itemSpacing: 12 });
actions.fills = [];
topbar.appendChild(actions);
actions.appendChild(button("Rescan all", "Neutral"));
actions.appendChild(button("Add domain", "Primary"));

// Stat tiles
const tileComponent = await figma.getNodeByIdAsync("2012:139");
const stats = figma.createAutoLayout("HORIZONTAL", { name: "Stats", itemSpacing: 16 });
stats.fills = [];
main.appendChild(stats);
stats.layoutSizingHorizontal = "FILL";

const tileData = [
  ["DOMAINS MONITORED", "6", "across 3 registrars"],
  ["CRITICAL", "2", "expired.badssl.com, wrong.host.badssl.com"],
  ["EXPIRING WITHIN 30 DAYS", "1", "soonest: gtbank.com, 22 days"],
  ["WEAK HEADERS", "4", "graded D or below"],
];
for (const [labelText, value, caption] of tileData) {
  const inst = tileComponent.createInstance();
  stats.appendChild(inst);
  inst.layoutSizingHorizontal = "FILL";
  inst.findOne((n) => n.name === "Label").characters = labelText;
  inst.findOne((n) => n.name === "Value").characters = value;
  inst.findOne((n) => n.name === "Caption").characters = caption;
  createdNodeIds.push(inst.id);
}

// Table
const table = figma.createAutoLayout("VERTICAL", { name: "Domain Table", itemSpacing: 0 });
table.fills = [paint(bgDefault)];
table.strokes = [paint(borderDefault)];
table.strokeWeight = 1;
["topLeftRadius", "topRightRadius", "bottomLeftRadius", "bottomRightRadius"].forEach((r) =>
  table.setBoundVariable(r, radius200)
);
table.clipsContent = true;
main.appendChild(table);
table.layoutSizingHorizontal = "FILL";

// Header row — column widths mirror Domain Row exactly
const head = figma.createAutoLayout("HORIZONTAL", { name: "Table Header", itemSpacing: 16 });
head.paddingLeft = 20;
head.paddingRight = 20;
head.paddingTop = 10;
head.paddingBottom = 10;
head.counterAxisAlignItems = "CENTER";
head.fills = [paint(bgTertiary)];
head.strokes = [paint(borderSecondary)];
head.strokeAlign = "INSIDE";
head.strokeTopWeight = 0;
head.strokeLeftWeight = 0;
head.strokeRightWeight = 0;
head.strokeBottomWeight = 1;
table.appendChild(head);
head.layoutSizingHorizontal = "FILL";

const columns = [
  ["DOMAIN", 268, false],
  ["CERTIFICATE", 190, false],
  ["REGISTRATION", 190, false],
  ["HEADERS", 130, false],
  ["LAST SCAN", 0, true],
];
for (const [title, width, fills] of columns) {
  const c = figma.createAutoLayout("HORIZONTAL", { name: "Col " + title });
  c.fills = [];
  head.appendChild(c);
  if (fills) c.layoutSizingHorizontal = "FILL";
  else c.resize(width, 16);
  c.layoutSizingVertical = "HUG";
  const t = text(title, { size: 10, style: "Medium", color: textTertiary });
  t.letterSpacing = { unit: "PERCENT", value: 6 };
  c.appendChild(t);
  if (fills) {
    c.primaryAxisAlignItems = "MAX";
    t.textAlignHorizontal = "RIGHT";
  }
}

// Rows — real output from `go run ./cmd/watchdog`
const rows = [
  ["gtbank.com",            "Warning",  "22 days",       "1670 days", "Positive", "A · 90",      "25 minutes ago"],
  ["paystack.com",          "Positive", "42 days",       "339 days",  "Positive", "A · 90",      "25 minutes ago"],
  ["google.com",            "Positive", "66 days",       "752 days",  "Danger",   "F · 15",      "25 minutes ago"],
  ["flutterwave.com",       "Positive", "39 days",       "951 days",  "Danger",   "F · 57",      "25 minutes ago"],
  ["expired.badssl.com",    "Danger",   "expired 4150d", "unknown",   "Danger",   "unreachable", "25 minutes ago"],
  ["wrong.host.badssl.com", "Danger",   "wrong host",    "unknown",   "Danger",   "unreachable", "25 minutes ago"],
];

for (const [domain, certScheme, certLabel, reg, gradeScheme, gradeLabel, scanned] of rows) {
  const inst = rowComponent.createInstance();
  table.appendChild(inst);
  inst.layoutSizingHorizontal = "FILL";
  inst.findOne((n) => n.name === "Domain").characters = domain;
  inst.findOne((n) => n.name === "RegDays").characters = reg;
  inst.findOne((n) => n.name === "LastScan").characters = scanned;
  inst.findOne((n) => n.name === "CertTag").setProperties({
    Scheme: certScheme, "Label#9765:0": certLabel,
  });
  inst.findOne((n) => n.name === "GradeTag").setProperties({
    Scheme: gradeScheme, "Label#9765:0": gradeLabel,
  });
  createdNodeIds.push(inst.id);
}

// The last row sits on the table's own bottom border; drop its divider.
table.children[table.children.length - 1].strokeBottomWeight = 0;

await screen.screenshot();

return { createdNodeIds, mutatedNodeIds, screen: screen.id };
