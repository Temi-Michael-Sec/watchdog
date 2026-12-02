// Watchdog — Figma build step 3 of 3
// Creates two more local components (Metric Card, Header Check Row) and builds
// the "Domain detail" (2008:61) and "Settings" (2008:62) screens.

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

const [buttonSet, dangerSet, inputSet, switchSet, tagSet] = await Promise.all([
  figma.importComponentSetByKeyAsync("cc8b558dc7d9684011b6b99ce8e6509399bc836b"),
  figma.importComponentSetByKeyAsync("3d3073170c1014cfacc5d047c23495cfed01e0a8"),
  figma.importComponentSetByKeyAsync("c28150b04d333d34ed9d2b77abd9f2f54e1a878a"),
  figma.importComponentSetByKeyAsync("7a8dc511d7173ec44c06ef0e8b1a5a6947c4a19c"),
  figma.importComponentSetByKeyAsync("0fcd16616b41884b21451ffa4a2fc98a03093b49"),
]);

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
  t.lineHeight = { unit: "PIXELS", value: Math.round(o.size * 1.45) };
  t.fills = [paint(o.color)];
  if (o.name) t.name = o.name;
  return t;
};

const button = (labelText, variant, set) => {
  const s = set || buttonSet;
  const v = s.children.find(
    (c) => c.name === "Variant=" + variant + ", State=Default, Size=Medium"
  ) || s.defaultVariant;
  const inst = v.createInstance();
  inst.setProperties({
    "Label#2:0": labelText,
    "Has Icon Start#4:128": false,
    "Has Icon End#4:64": false,
  });
  return inst;
};

const input = (labelText, value, description) => {
  const v = inputSet.children.find(
    (c) => c.name === "State=Default, Value Type=Default"
  ) || inputSet.defaultVariant;
  const inst = v.createInstance();
  const props = {
    "Has Label#57:0": true,
    "Label#280:41": labelText,
    "Value#630:14": value,
    "Has Error#72:6": false,
    "Has Description#611:20": !!description,
  };
  if (description) props["Description#611:27"] = description;
  inst.setProperties(props);
  return inst;
};

const toggle = (labelText, description, checked) => {
  const v = switchSet.children.find(
    (c) => c.name === "State=Default, Value Type=" + (checked ? "Checked" : "Unchecked")
  ) || switchSet.defaultVariant;
  const inst = v.createInstance();
  inst.setProperties({
    "Has Label#373:0": true,
    "Label#373:6": labelText,
    "Has Description#2137:0": true,
    "Description#305:3": description,
  });
  return inst;
};

const tag = (scheme, labelText) => {
  const v = tagSet.children.find(
    (c) => c.name === "Scheme=" + scheme + ", State=Default, Variant=Secondary"
  ) || tagSet.defaultVariant;
  const inst = v.createInstance();
  inst.setProperties({ "Label#9765:0": labelText, "Removable#147:0": false });
  return inst;
};

const cardFrame = (name) => {
  const c = figma.createAutoLayout("VERTICAL", { name: name, itemSpacing: 18 });
  c.paddingTop = 22;
  c.paddingBottom = 22;
  c.paddingLeft = 22;
  c.paddingRight = 22;
  c.fills = [paint(bgDefault)];
  c.strokes = [paint(borderDefault)];
  c.strokeWeight = 1;
  ["topLeftRadius", "topRightRadius", "bottomLeftRadius", "bottomRightRadius"].forEach((r) =>
    c.setBoundVariable(r, radius200)
  );
  return c;
};

const createdNodeIds = [];

// ---------------- local components ----------------
const metric = figma.createComponent();
metric.name = "Metric Card";
metric.layoutMode = "VERTICAL";
metric.itemSpacing = 6;
metric.paddingTop = 20;
metric.paddingBottom = 20;
metric.paddingLeft = 22;
metric.paddingRight = 22;
metric.fills = [paint(bgDefault)];
metric.strokes = [paint(borderDefault)];
metric.strokeWeight = 1;
["topLeftRadius", "topRightRadius", "bottomLeftRadius", "bottomRightRadius"].forEach((r) =>
  metric.setBoundVariable(r, radius200)
);
metric.resize(360, 132);
metric.x = 320;
metric.y = 1500;
metric.appendChild(text("TLS CERTIFICATE", { size: 10, style: "Medium", color: textTertiary, name: "Label" }));
metric.appendChild(text("22 days", { size: 28, style: "Semi Bold", color: textDefault, name: "Value" }));
metric.appendChild(text("expires 14 Sep 2026", { size: 12, style: "Regular", mono: true, color: textSecondary, name: "Sub" }));
metric.appendChild(text("GlobalSign Atlas R46 DV TLS CA", { size: 11, style: "Regular", color: textTertiary, name: "Meta" }));
createdNodeIds.push(metric.id);

const checkRow = figma.createComponent();
checkRow.name = "Header Check Row";
checkRow.layoutMode = "HORIZONTAL";
checkRow.counterAxisAlignItems = "CENTER";
checkRow.itemSpacing = 16;
checkRow.paddingTop = 12;
checkRow.paddingBottom = 12;
checkRow.fills = [];
checkRow.strokes = [paint(borderSecondary)];
checkRow.strokeAlign = "INSIDE";
checkRow.strokeTopWeight = 0;
checkRow.strokeLeftWeight = 0;
checkRow.strokeRightWeight = 0;
checkRow.strokeBottomWeight = 1;
checkRow.resize(1092, 44);
checkRow.x = 320;
checkRow.y = 1680;

const rowCell = (name, width, fills) => {
  const c = figma.createAutoLayout("HORIZONTAL", { name: name, itemSpacing: 8 });
  c.fills = [];
  c.counterAxisAlignItems = "CENTER";
  checkRow.appendChild(c);
  if (fills) c.layoutSizingHorizontal = "FILL";
  else c.resize(width, 18);
  c.layoutSizingVertical = "HUG";
  return c;
};
rowCell("Cell Header", 300).appendChild(
  text("Strict-Transport-Security", { size: 13, style: "Medium", mono: true, color: textDefault, name: "HeaderName" })
);
rowCell("Cell Score", 80).appendChild(
  text("25/25", { size: 13, style: "Regular", mono: true, color: textSecondary, name: "Score" })
);
const noteCell = rowCell("Cell Note", 0, true);
noteCell.appendChild(
  text("—", { size: 12, style: "Regular", color: textTertiary, name: "Note" })
);
createdNodeIds.push(checkRow.id);

const sidebarComponent = await figma.getNodeByIdAsync("2009:82");
const mainFor = (screen) => {
  const sb = sidebarComponent.createInstance();
  screen.appendChild(sb);
  sb.layoutSizingVertical = "FILL";
  const m = figma.createAutoLayout("VERTICAL", { name: "Main", itemSpacing: 24 });
  m.paddingTop = 32;
  m.paddingBottom = 32;
  m.paddingLeft = 32;
  m.paddingRight = 32;
  m.fills = [paint(bgSecondary)];
  screen.appendChild(m);
  m.layoutSizingHorizontal = "FILL";
  m.layoutSizingVertical = "FILL";
  return m;
};

// ============ 4 · Domain detail ============
const detail = await figma.getNodeByIdAsync("2008:61");
const dMain = mainFor(detail);

dMain.appendChild(text("Domains  ›  gtbank.com", { size: 11, style: "Regular", color: textTertiary }));

const dHead = figma.createAutoLayout("HORIZONTAL", { name: "Header" });
dHead.fills = [];
dHead.counterAxisAlignItems = "CENTER";
dHead.primaryAxisAlignItems = "SPACE_BETWEEN";
dMain.appendChild(dHead);
dHead.layoutSizingHorizontal = "FILL";

const titleRow = figma.createAutoLayout("HORIZONTAL", { name: "Title", itemSpacing: 12 });
titleRow.fills = [];
titleRow.counterAxisAlignItems = "CENTER";
dHead.appendChild(titleRow);
titleRow.appendChild(text("gtbank.com", { size: 24, style: "Medium", mono: true, color: textDefault }));
titleRow.appendChild(tag("Warning", "Expiring soon"));

const dActions = figma.createAutoLayout("HORIZONTAL", { name: "Actions", itemSpacing: 12 });
dActions.fills = [];
dHead.appendChild(dActions);
dActions.appendChild(button("Rescan", "Neutral"));
dActions.appendChild(button("Alert settings", "Subtle"));

const metrics = figma.createAutoLayout("HORIZONTAL", { name: "Metrics", itemSpacing: 16 });
metrics.fills = [];
dMain.appendChild(metrics);
metrics.layoutSizingHorizontal = "FILL";

const metricData = [
  ["TLS CERTIFICATE", "22 days", "expires 14 Sep 2026", "GlobalSign Atlas R46 DV TLS CA 2026 Q2"],
  ["DOMAIN REGISTRATION", "1670 days", "expires 21 Mar 2031", "MarkMonitor Inc. · source: RDAP"],
  ["SECURITY HEADERS", "A · 90", "90 of 100 points", "one deduction, see breakdown"],
];
for (const [l, v, s, m] of metricData) {
  const inst = metric.createInstance();
  metrics.appendChild(inst);
  inst.layoutSizingHorizontal = "FILL";
  inst.findOne((n) => n.name === "Label").characters = l;
  inst.findOne((n) => n.name === "Value").characters = v;
  inst.findOne((n) => n.name === "Sub").characters = s;
  inst.findOne((n) => n.name === "Meta").characters = m;
}

const breakdown = cardFrame("Header breakdown");
dMain.appendChild(breakdown);
breakdown.layoutSizingHorizontal = "FILL";
breakdown.itemSpacing = 0;

const bHead = figma.createAutoLayout("VERTICAL", { name: "Breakdown heading", itemSpacing: 3 });
bHead.fills = [];
bHead.paddingBottom = 12;
breakdown.appendChild(bHead);
bHead.layoutSizingHorizontal = "FILL";
bHead.appendChild(text("Header grade breakdown", { size: 14, style: "Semi Bold", color: textDefault }));
bHead.appendChild(
  text("Weights sum to 100, so the score reads directly as a percentage.", {
    size: 12, style: "Regular", color: textSecondary,
  })
);

const checkData = [
  ["Strict-Transport-Security", "25/25", "—"],
  ["Content-Security-Policy", "15/25", "allows unsafe-inline or unsafe-eval, which undercuts most of the protection"],
  ["X-Frame-Options", "15/15", "—"],
  ["X-Content-Type-Options", "15/15", "—"],
  ["Referrer-Policy", "10/10", "—"],
  ["Permissions-Policy", "10/10", "—"],
];
for (const [name, score, note] of checkData) {
  const inst = checkRow.createInstance();
  breakdown.appendChild(inst);
  inst.layoutSizingHorizontal = "FILL";
  inst.findOne((n) => n.name === "HeaderName").characters = name;
  inst.findOne((n) => n.name === "Score").characters = score;
  inst.findOne((n) => n.name === "Note").characters = note;
}
breakdown.children[breakdown.children.length - 1].strokeBottomWeight = 0;

// ============ 5 · Settings ============
const settings = await figma.getNodeByIdAsync("2008:62");
const sMain = mainFor(settings);

const sHead = figma.createAutoLayout("VERTICAL", { name: "Heading", itemSpacing: 4 });
sHead.fills = [];
sMain.appendChild(sHead);
sHead.layoutSizingHorizontal = "FILL";
sHead.appendChild(text("Settings", { size: 24, style: "Semi Bold", color: textDefault }));
sHead.appendChild(
  text("Where alerts go, and when they fire.", { size: 13, style: "Regular", color: textSecondary })
);

const alertsCard = cardFrame("Alerts");
sMain.appendChild(alertsCard);
alertsCard.resize(720, 100);
alertsCard.layoutSizingVertical = "HUG";
alertsCard.appendChild(text("Alerts", { size: 14, style: "Semi Bold", color: textDefault }));

const alertEmail = input("Alert email", "you@example.com", "Delivered via Resend.");
alertsCard.appendChild(alertEmail);
alertEmail.layoutSizingHorizontal = "FILL";

const webhook = input("Webhook URL (optional)", "https://hooks.example.com/watchdog");
alertsCard.appendChild(webhook);
webhook.layoutSizingHorizontal = "FILL";

const thresholds = figma.createAutoLayout("VERTICAL", { name: "Thresholds", itemSpacing: 14 });
thresholds.fills = [];
alertsCard.appendChild(thresholds);
thresholds.layoutSizingHorizontal = "FILL";
for (const inst of [
  toggle("30 and 14 days out", "Early warning, while renewal is still routine.", true),
  toggle("7 days out", "Escalation — someone needs to own it by now.", true),
  toggle("1 day out", "Last call before the browser starts showing a warning.", true),
]) {
  thresholds.appendChild(inst);
  inst.layoutSizingHorizontal = "FILL";
}

const scanCard = cardFrame("Scanning");
sMain.appendChild(scanCard);
scanCard.resize(720, 100);
scanCard.layoutSizingVertical = "HUG";
scanCard.appendChild(text("Scanning", { size: 14, style: "Semi Bold", color: textDefault }));
const scanTime = input("Daily scan time", "02:00 UTC", "One full pass across every domain.");
scanCard.appendChild(scanTime);
scanTime.layoutSizingHorizontal = "FILL";
const rdapToggle = toggle(
  "Retry domains with no RDAP coverage",
  "Some ccTLDs, .ng among them, often return nothing. Expiry stays “unknown” rather than guessed.",
  false
);
scanCard.appendChild(rdapToggle);
rdapToggle.layoutSizingHorizontal = "FILL";

const dangerCard = cardFrame("Danger zone");
sMain.appendChild(dangerCard);
dangerCard.resize(720, 100);
dangerCard.layoutSizingVertical = "HUG";
dangerCard.appendChild(text("Danger zone", { size: 14, style: "Semi Bold", color: textDefault }));
dangerCard.appendChild(
  text("Removes every domain and its scan history. This cannot be undone.", {
    size: 12, style: "Regular", color: textSecondary,
  })
);
dangerCard.appendChild(button("Delete all domains", "Primary", dangerSet));

await detail.screenshot();
await settings.screenshot();

return { createdNodeIds };
