// Watchdog — Figma build step 2 of 3
// Builds the "Sign in" (2008:58) and "Add domain" (2008:60) screens.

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
  bgDefault, bgSecondary, borderDefault, borderSecondary,
  textDefault, textSecondary, textTertiary, textBrand, radius200, radius400,
] = await Promise.all([
  V("a4865545b526a5b3399a512667f40c9efe0c2fc4"),
  V("34f184ba91e9ebb52258b767a603f5c2c97956a2"),
  V("395870afebb3397e858358930ffdd69a5ec0f73d"),
  V("b146978dd976855f9098c55f47eaf146f5631994"),
  V("cf92d4e8c6a5a5ed82f024d47d11c21d5162ac3c"),
  V("3184ed9d395b6588f571919557ce051337792211"),
  V("f473990ee342226b34daedc73ed5d4491a678dbe"),
  V("7c9e4f0b25b0651d843b58d858d4215cb02d8ba7"),
  V("9e82491aff6fe809fe71856da5612db502221455"),
  V("d4059efdadbf34adac496b82f42a8047ffb84483"),
]);

const [buttonSet, inputSet, switchSet] = await Promise.all([
  figma.importComponentSetByKeyAsync("cc8b558dc7d9684011b6b99ce8e6509399bc836b"),
  figma.importComponentSetByKeyAsync("c28150b04d333d34ed9d2b77abd9f2f54e1a878a"),
  figma.importComponentSetByKeyAsync("7a8dc511d7173ec44c06ef0e8b1a5a6947c4a19c"),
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

const card = (name, width) => {
  const c = figma.createAutoLayout("VERTICAL", { name: name, itemSpacing: 20 });
  c.paddingTop = 28;
  c.paddingBottom = 28;
  c.paddingLeft = 28;
  c.paddingRight = 28;
  c.fills = [paint(bgDefault)];
  c.strokes = [paint(borderDefault)];
  c.strokeWeight = 1;
  ["topLeftRadius", "topRightRadius", "bottomLeftRadius", "bottomRightRadius"].forEach((r) =>
    c.setBoundVariable(r, width === 400 ? radius400 : radius200)
  );
  return c;
};

const createdNodeIds = [];

// ============ 1 · Sign in ============
const signin = await figma.getNodeByIdAsync("2008:58");
signin.primaryAxisAlignItems = "CENTER";
signin.counterAxisAlignItems = "CENTER";
signin.fills = [paint(bgSecondary)];

const loginCard = card("Sign in card", 400);
signin.appendChild(loginCard);
loginCard.resize(400, 100);
loginCard.layoutSizingVertical = "HUG";

const brandRow = figma.createAutoLayout("HORIZONTAL", { name: "Wordmark", itemSpacing: 8 });
brandRow.fills = [];
brandRow.counterAxisAlignItems = "CENTER";
loginCard.appendChild(brandRow);
const mark = figma.createNodeFromSvg(
  '<svg width="24" height="24" viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">' +
    '<path d="M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10Z" stroke="#000000" stroke-width="2" stroke-linejoin="round"/>' +
    '<path d="m8.5 12 2.5 2.5 4.5-4.5" stroke="#000000" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>'
);
mark.name = "icon/shield-check";
mark.resize(24, 24);
mark.findAll(() => true).forEach((n) => {
  if ("strokes" in n && n.strokes.length) n.strokes = [paint(textBrand)];
});
brandRow.appendChild(mark);
brandRow.appendChild(text("Watchdog", { size: 18, style: "Semi Bold", color: textDefault }));

const intro = figma.createAutoLayout("VERTICAL", { name: "Intro", itemSpacing: 4 });
intro.fills = [];
loginCard.appendChild(intro);
intro.layoutSizingHorizontal = "FILL";
intro.appendChild(text("Sign in", { size: 20, style: "Semi Bold", color: textDefault }));
const blurb = text(
  "Certificates, domain registration and security headers for every site you run — on one page.",
  { size: 13, style: "Regular", color: textSecondary }
);
intro.appendChild(blurb);
blurb.layoutSizingHorizontal = "FILL";
blurb.textAutoResize = "HEIGHT";

const fields = figma.createAutoLayout("VERTICAL", { name: "Fields", itemSpacing: 14 });
fields.fills = [];
loginCard.appendChild(fields);
fields.layoutSizingHorizontal = "FILL";
for (const inst of [
  input("Email", "you@example.com"),
  input("Password", "••••••••••"),
]) {
  fields.appendChild(inst);
  inst.layoutSizingHorizontal = "FILL";
}

const signinButton = button("Sign in", "Primary");
loginCard.appendChild(signinButton);
signinButton.layoutSizingHorizontal = "FILL";

const footnote = text("No account yet? Create one", { size: 12, style: "Medium", color: textBrand });
loginCard.appendChild(footnote);
footnote.layoutSizingHorizontal = "FILL";
footnote.textAlignHorizontal = "CENTER";
createdNodeIds.push(loginCard.id);

// ============ 3 · Add domain ============
const addScreen = await figma.getNodeByIdAsync("2008:60");
const sidebarComponent = await figma.getNodeByIdAsync("2009:82");
const sidebar = sidebarComponent.createInstance();
addScreen.appendChild(sidebar);
sidebar.layoutSizingVertical = "FILL";

const main = figma.createAutoLayout("VERTICAL", { name: "Main", itemSpacing: 24 });
main.paddingTop = 32;
main.paddingBottom = 32;
main.paddingLeft = 32;
main.paddingRight = 32;
main.fills = [paint(bgSecondary)];
addScreen.appendChild(main);
main.layoutSizingHorizontal = "FILL";
main.layoutSizingVertical = "FILL";

const addHeading = figma.createAutoLayout("VERTICAL", { name: "Heading", itemSpacing: 4 });
addHeading.fills = [];
main.appendChild(addHeading);
addHeading.layoutSizingHorizontal = "FILL";
addHeading.appendChild(text("Add domain", { size: 24, style: "Semi Bold", color: textDefault }));
addHeading.appendChild(
  text("No agent to install and no API key. Watchdog only reads what the domain already tells the public internet.", {
    size: 13, style: "Regular", color: textSecondary,
  })
);

const columns = figma.createAutoLayout("HORIZONTAL", { name: "Columns", itemSpacing: 24 });
columns.fills = [];
columns.counterAxisAlignItems = "MIN";
main.appendChild(columns);
columns.layoutSizingHorizontal = "FILL";

const formCard = card("Add domain form", 620);
columns.appendChild(formCard);
formCard.resize(620, 100);
formCard.layoutSizingVertical = "HUG";

const domainInput = input(
  "Domain",
  "gtbank.com",
  "Paste a full URL if it is easier — the scheme, path and port are stripped."
);
formCard.appendChild(domainInput);
domainInput.layoutSizingHorizontal = "FILL";

const toggles = figma.createAutoLayout("VERTICAL", { name: "Options", itemSpacing: 16 });
toggles.fills = [];
formCard.appendChild(toggles);
toggles.layoutSizingHorizontal = "FILL";
for (const inst of [
  toggle("Email me before anything expires", "Alerts at 30, 14, 7 and 1 days before the deadline.", true),
  toggle("Grade security headers", "Adds an A–F rubric across six response headers.", true),
]) {
  toggles.appendChild(inst);
  inst.layoutSizingHorizontal = "FILL";
}

const formActions = figma.createAutoLayout("HORIZONTAL", { name: "Actions", itemSpacing: 12 });
formActions.fills = [];
formActions.primaryAxisAlignItems = "MAX";
formCard.appendChild(formActions);
formActions.layoutSizingHorizontal = "FILL";
formActions.appendChild(button("Cancel", "Subtle"));
formActions.appendChild(button("Add and scan now", "Primary"));

// Explainer column
const explain = card("What gets checked", 400);
columns.appendChild(explain);
explain.resize(380, 100);
explain.layoutSizingVertical = "HUG";
explain.itemSpacing = 18;
explain.appendChild(
  text("What gets checked", { size: 14, style: "Semi Bold", color: textDefault })
);

const checks = [
  ["Certificate", "Expiry, issuer, and whether the certificate is actually valid for this hostname."],
  ["Registration", "Expiry and registrar via RDAP. Shown as “unknown” when the registry has no answer — never guessed."],
  ["Headers", "HSTS, CSP, X-Frame-Options, X-Content-Type-Options, Referrer-Policy and Permissions-Policy."],
];
for (const [title, body] of checks) {
  const item = figma.createAutoLayout("VERTICAL", { name: "Check " + title, itemSpacing: 3 });
  item.fills = [];
  explain.appendChild(item);
  item.layoutSizingHorizontal = "FILL";
  item.appendChild(text(title, { size: 12, style: "Medium", color: textDefault }));
  const body_ = text(body, { size: 12, style: "Regular", color: textSecondary });
  item.appendChild(body_);
  body_.layoutSizingHorizontal = "FILL";
  body_.textAutoResize = "HEIGHT";
}
createdNodeIds.push(formCard.id, explain.id);

await signin.screenshot();
await addScreen.screenshot();

return { createdNodeIds };
