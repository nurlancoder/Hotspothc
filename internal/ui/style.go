package ui

// css is the whole look of the app. Every widget type that appears in the
// window gets explicit colours (and no theme background images), so neither
// the desktop theme nor the user's gtk.css can make parts of the window light.
//
// Palette: black and hot red.
//
//	bg        #09090b   window
//	surface   #121215   cards
//	raised    #19191e   inputs, tiles, rows
//	line      #26262d   borders
//	text      #f4f4f5   primary text
//	muted     #a1a1aa   secondary text
//	hot       #ff2d55 → #ff6a2b (gradient), solid #ff3b4f
//	warn      #f5a524   warnings
const css = `
window, window.background {
  background-color: #09090b;
  color: #f4f4f5;
}
box, grid, viewport, scrolledwindow, overlay, revealer, centerbox, stack,
flowbox, flowboxchild {
  background: transparent;
  color: inherit;
}
flowboxchild { padding: 0; border: none; outline: none; }
label { color: inherit; }
image { -gtk-icon-shadow: none; }

/* ---------- header ---------- */
headerbar, headerbar:backdrop {
  background-image: none;
  background-color: #09090b;
  color: #f4f4f5;
  border-bottom: 1px solid #1c1c21;
  box-shadow: none;
  min-height: 48px;
}
headerbar button, windowcontrols button {
  background-image: none; background-color: transparent;
  border-color: transparent; color: #d4d4d8; box-shadow: none;
}
headerbar button:hover, windowcontrols button:hover { background-color: #1c1c21; }
.app-title { font-weight: 800; font-size: 1.02em; letter-spacing: 0.3px; }
.app-subtitle { font-size: 0.8em; color: #a1a1aa; }
.app-subtitle.on { color: #ff5c73; }
.app-logo {
  min-width: 28px; min-height: 28px; border-radius: 9px;
  background-image: linear-gradient(135deg, #ff2d55, #ff6a2b);
  color: #ffffff;
  box-shadow: 0 2px 10px rgba(255, 45, 85, 0.45);
}

/* ---------- cards ---------- */
.card {
  background-color: #121215;
  border: 1px solid #222228;
  border-radius: 18px;
  padding: 18px;
}
.card-title { font-weight: 800; font-size: 1.02em; color: #f4f4f5; }
.card-caption { color: #a1a1aa; font-size: 0.86em; }
.section-icon {
  min-width: 30px; min-height: 30px; border-radius: 9px;
  background-color: rgba(255, 59, 79, 0.12); color: #ff5c73;
}

/* ---------- status card ---------- */
.hero {
  padding: 22px;
  border-radius: 22px;
  background-image: linear-gradient(160deg, #17171b, #101013);
  border: 1px solid #26262d;
}
.hero.on {
  background-image: linear-gradient(150deg, #3a0b16, #1a0a0e 55%, #110b0d);
  border-color: #5c1424;
  box-shadow: 0 12px 40px rgba(255, 45, 85, 0.14);
}
.hero.stale {
  background-image: linear-gradient(150deg, #2c1f08, #15120c 60%);
  border-color: #5a4314;
}
.hero-badge {
  min-width: 64px; min-height: 64px; border-radius: 20px;
  background-color: #1d1d22; color: #71717a;
}
.hero.on .hero-badge {
  background-image: linear-gradient(135deg, #ff2d55, #ff6a2b);
  color: #ffffff;
  box-shadow: 0 0 0 6px rgba(255, 45, 85, 0.14), 0 10px 28px rgba(255, 45, 85, 0.45);
  animation: pulse 2.4s ease-in-out infinite;
}
@keyframes pulse {
  0%   { box-shadow: 0 0 0 4px rgba(255, 45, 85, 0.18), 0 10px 28px rgba(255, 45, 85, 0.40); }
  50%  { box-shadow: 0 0 0 10px rgba(255, 45, 85, 0.05), 0 10px 34px rgba(255, 45, 85, 0.55); }
  100% { box-shadow: 0 0 0 4px rgba(255, 45, 85, 0.18), 0 10px 28px rgba(255, 45, 85, 0.40); }
}
.hero.stale .hero-badge { background-color: #3a2a0b; color: #f5a524; }
.hero-title { font-size: 1.45em; font-weight: 800; color: #fafafa; }
.hero-sub { color: #b4b4bb; }
.chip {
  padding: 3px 10px; border-radius: 999px; font-size: 0.8em; font-weight: 700;
  background-color: #1d1d22; color: #c4c4cc; border: 1px solid #2c2c33;
}
.chip.on { background-color: rgba(255, 45, 85, 0.14); color: #ff8a9b; border-color: rgba(255, 45, 85, 0.38); }
.chip.warn { background-color: rgba(245, 165, 36, 0.12); color: #fcc463; border-color: rgba(245, 165, 36, 0.35); }

/* ---------- buttons ---------- */
button {
  background-image: none; background-color: #19191e; color: #f4f4f5;
  border: 1px solid #2c2c33; border-radius: 12px;
  box-shadow: none; text-shadow: none; -gtk-icon-shadow: none;
  padding: 6px 12px; outline: none;
  transition: background-color 150ms ease, border-color 150ms ease, box-shadow 150ms ease;
}
button:hover { background-color: #222228; border-color: #3a3a43; }
button:active { background-color: #2a2a31; }
button:focus-visible { box-shadow: 0 0 0 3px rgba(255, 45, 85, 0.35); border-color: #ff3b4f; }
button box, button label, button image { background: transparent; color: inherit; }
button.flat { background-color: transparent; border-color: transparent; }
button.flat:hover { background-color: rgba(255, 255, 255, 0.06); }
button.icon { padding: 0; min-width: 40px; min-height: 40px; color: #d4d4d8; }
button.icon:hover { color: #ff5c73; }
button.small { min-width: 28px; min-height: 28px; border-radius: 8px; }
.power {
  padding: 12px 30px; border-radius: 16px; font-weight: 800; font-size: 1.08em;
  min-height: 28px; letter-spacing: 0.2px;
}
.power.start {
  background-image: linear-gradient(135deg, #ff2d55, #ff6a2b);
  border-color: transparent; color: #ffffff;
  box-shadow: 0 10px 26px rgba(255, 45, 85, 0.38);
}
.power.start:hover {
  background-image: linear-gradient(135deg, #ff4468, #ff7d45);
  box-shadow: 0 12px 30px rgba(255, 45, 85, 0.5);
}
.power.stop {
  background-image: none; background-color: #0d0d10;
  border: 1px solid #ff3b4f; color: #ff6b7f;
}
.power.stop:hover { background-color: rgba(255, 45, 85, 0.14); color: #ffffff; }
.power.clean {
  background-image: none; background-color: rgba(245, 165, 36, 0.14);
  border-color: rgba(245, 165, 36, 0.5); color: #fcc463;
}
button:disabled, .power:disabled { opacity: 0.45; box-shadow: none; }
spinner { color: inherit; }

/* ---------- banners ---------- */
.banner {
  border-radius: 14px; padding: 12px 14px;
  border: 1px solid #26262d; background-color: #121215; color: #e4e4e7;
}
.banner label { color: inherit; }
.banner.error { background-color: #26080d; border-color: #6e1626; color: #fecdd3; }
.banner.error image { color: #ff3b4f; }
.banner.ok { background-color: #121215; border-color: #2a2a31; color: #e4e4e7; }
.banner.ok image { color: #ff5c73; }
.banner.warn { background-color: #231a08; border-color: #5a4314; color: #fde7b0; }
.banner.warn image { color: #f5a524; }

/* ---------- stat tiles ---------- */
.tile {
  background-color: #121215; border: 1px solid #222228; border-radius: 16px;
  padding: 14px 16px;
}
.tile-label { color: #a1a1aa; font-size: 0.78em; font-weight: 700; }
.tile-value { font-size: 1.5em; font-weight: 800; color: #fafafa; }
.tile-icon { color: #ff5c73; }
.tile.down .tile-icon { color: #ff6a2b; }
.tile.up .tile-icon { color: #ff2d55; }
.slot { min-height: 6px; border-radius: 999px; background-color: #26262d; }
.slot.on { background-image: linear-gradient(90deg, #ff2d55, #ff6a2b); }
.slots.full .slot.on { background-image: none; background-color: #f5a524; }

/* ---------- inputs ---------- */
.field-label { color: #c4c4cc; font-size: 0.86em; font-weight: 700; }
entry, passwordentry {
  background-image: none; background-color: #19191e; color: #fafafa;
  border: 1px solid #2c2c33; border-radius: 12px;
  min-height: 40px; padding: 0 12px;
  caret-color: #ff5c73; box-shadow: none; outline: none;
  transition: border-color 150ms ease, box-shadow 150ms ease;
}
entry > text, passwordentry > text { background: transparent; color: #fafafa; }
entry > text > placeholder, passwordentry > text > placeholder { color: #5f5f68; }
entry image, passwordentry image { color: #a1a1aa; }
entry image:hover, passwordentry image:hover { color: #ff5c73; }
entry:focus-within, passwordentry:focus-within {
  border-color: #ff3b4f; box-shadow: 0 0 0 3px rgba(255, 45, 85, 0.18);
}
entry.invalid, passwordentry.invalid { border-color: #b7791f; }
entry:disabled, passwordentry:disabled { opacity: 0.55; }
selection, text selection, label selection { background-color: #8f1d33; color: #ffffff; }
.hint { color: #f5a524; font-size: 0.84em; }
.mono { font-family: "JetBrains Mono", "Fira Code", "DejaVu Sans Mono", monospace; }

.option { padding: 11px 0; }
.option.divided { border-top: 1px solid #1f1f25; }
.option-icon {
  min-width: 34px; min-height: 34px; border-radius: 10px;
  background-color: #19191e; color: #ff5c73; border: 1px solid #26262d;
}
.option-title { font-weight: 700; color: #f4f4f5; }
.option-sub { color: #a1a1aa; font-size: 0.83em; }

switch {
  background-image: none; background-color: #2a2a31; border: 1px solid #34343c; border-radius: 999px;
  min-width: 44px; min-height: 24px; outline: none;
  transition: background-color 150ms ease;
}
switch:checked {
  background-image: linear-gradient(90deg, #ff2d55, #ff6a2b);
  border-color: transparent;
}
switch > slider, switch slider {
  background-image: none; background-color: #fafafa; border: none; border-radius: 999px;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.5);
  min-width: 20px; min-height: 20px; margin: 2px;
}
switch image { color: transparent; }
switch:disabled { opacity: 0.45; }
switch:focus-visible { box-shadow: 0 0 0 3px rgba(255, 45, 85, 0.35); }

dropdown > button { min-height: 34px; border-radius: 10px; padding: 4px 10px; }
dropdown > button arrow { color: #a1a1aa; }
popover, popover > contents, popover > arrow {
  background-image: none; background-color: #19191e; color: #f4f4f5;
}
popover > contents { border: 1px solid #2c2c33; border-radius: 12px; box-shadow: 0 12px 32px rgba(0, 0, 0, 0.6); padding: 4px; }
popover box, popover scrolledwindow, popover viewport, popover listview { background: transparent; }
listview > row { color: #f4f4f5; border-radius: 8px; padding: 6px 10px; }
listview > row:hover, listview > row:selected { background-color: rgba(255, 45, 85, 0.16); color: #ffffff; }
listview > row label, listview > row box, listview > row image { background: transparent; color: inherit; }

/* ---------- QR ---------- */
.qr-frame {
  background-color: #ffffff; border-radius: 16px; padding: 12px;
  box-shadow: 0 0 0 1px rgba(255, 45, 85, 0.35), 0 14px 34px rgba(255, 45, 85, 0.18);
}
.qr-empty {
  background-color: #19191e; border: 1px dashed #3a3a43; border-radius: 16px;
  min-width: 196px; min-height: 196px; color: #71717a;
}
.qr-empty image { color: #52525b; }
.step-num {
  min-width: 24px; min-height: 24px; border-radius: 999px; font-weight: 800; font-size: 0.8em;
  background-color: rgba(255, 45, 85, 0.14); color: #ff6b7f;
}
.step-text { color: #d4d4d8; }
.qr-ssid { font-weight: 800; font-size: 1.1em; color: #fafafa; }
.secret {
  color: #c4c4cc; font-size: 0.84em; padding: 8px 10px; border-radius: 10px;
  background-color: #19191e; border: 1px solid #26262d;
}
.secret image { color: #f5a524; }

/* ---------- devices ---------- */
list, list.devices { background: transparent; }
list > row {
  background-color: #17171b; border: 1px solid #24242a; border-radius: 14px;
  margin-bottom: 8px; padding: 0; color: #f4f4f5; outline: none;
  transition: background-color 150ms ease, border-color 150ms ease;
}
list > row:hover { background-color: #1b1b20; border-color: #3a1a22; }
list > row.gone { background-color: #111114; border-color: #1d1d22; }
list > row.gone .avatar { opacity: 0.45; }
list > row box, list > row label, list > row stack, list > row editablelabel { background: transparent; }
.device { padding: 12px 14px; }
.avatar {
  min-width: 42px; min-height: 42px; border-radius: 13px;
  font-weight: 800; font-size: 1em; color: #ffffff;
}
.av0 { background-image: linear-gradient(135deg, #ff2d55, #ff6a2b); }
.av1 { background-image: linear-gradient(135deg, #b0102c, #ff3b4f); }
.av2 { background-image: linear-gradient(135deg, #ff6a2b, #ffa62b); }
.av3 { background-image: linear-gradient(135deg, #7a0c22, #d91a3c); }
.av4 { background-image: linear-gradient(135deg, #e11d48, #fb7185); }
.av5 { background-image: linear-gradient(135deg, #3f3f46, #71717a); }
editablelabel { color: #fafafa; font-weight: 700; }
editablelabel > stack > text { background-color: #09090b; color: #fafafa; border-radius: 8px; padding: 2px 6px; }
.addr { color: #a1a1aa; font-size: 0.84em; }
.usage { color: #c4c4cc; font-size: 0.84em; }
.usage image { color: #ff5c73; }
.pill {
  padding: 2px 10px; border-radius: 999px; font-size: 0.76em; font-weight: 800;
}
.pill.on { background-color: rgba(255, 45, 85, 0.16); color: #ff8a9b; }
.pill.off { background-color: #1d1d22; color: #8b8b94; }
.count-badge {
  padding: 2px 10px; border-radius: 999px; font-weight: 800; font-size: 0.85em;
  background-color: #1d1d22; color: #e4e4e7;
}
.count-badge.full { background-color: rgba(245, 165, 36, 0.15); color: #fcc463; }
.empty { padding: 26px 12px; }
.empty-icon { color: #3f3f46; }
.empty-title { font-weight: 700; color: #d4d4d8; }
.empty-sub { color: #8b8b94; font-size: 0.86em; }

/* ---------- toast ---------- */
.toast {
  background-color: #19191e; color: #fafafa; border: 1px solid #ff3b4f;
  border-radius: 999px; padding: 9px 20px; margin-bottom: 22px;
  box-shadow: 0 12px 32px rgba(0, 0, 0, 0.6); font-weight: 700;
}

scrollbar { background: transparent; border: none; }
scrollbar slider { background-color: #2f2f37; border-radius: 999px; min-width: 6px; min-height: 6px; }
scrollbar slider:hover { background-color: #ff3b4f; }
tooltip, tooltip.background {
  background-color: #050506; color: #f4f4f5; border: 1px solid #2c2c33; border-radius: 8px;
}
tooltip box, tooltip label { background: transparent; color: inherit; }
`
