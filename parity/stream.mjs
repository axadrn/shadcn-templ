// Usage: node stream.mjs <example> [selector to click...] [--jobs=1]
// Clicks through an example that streams on the shadcn reference and on our
// preview, records every state the page shows until it has been still for two
// seconds, and compares the two: the sequence of DOM states with their text,
// and when each one appeared.
import { chromium } from "playwright";

const [name, ...rest] = process.argv.slice(2);
const clicks = rest.filter((a) => !a.startsWith("--"));
if (!clicks.length) clicks.push('button:has-text("Replay")');
const SHADCN = (process.env.SHADCN_URL || "http://localhost:3100") + "/examples/base/";
const TEMPL = (process.env.TEMPL_URL || "http://localhost:8090") + "/preview/";
const TIME_TOLERANCE = 250;

// Records the body on every mutation; states that show nothing new are one.
function record() {
  const SKIP = new Set(["SCRIPT", "STYLE", "LINK", "TEMPLATE", "NOSCRIPT"]);
  const IGNORE = /^(class|style|id|nonce|data-templ-.*|data-starting-style|data-ending-style|aria-controls)$/;
  const walk = (el) => {
    let out = "";
    for (const c of el.childNodes) {
      if (c.nodeType === 3) out += c.nodeValue;
      if (c.nodeType !== 1 || SKIP.has(c.tagName) || c.hidden || c.hasAttribute("data-templ-portal")) continue;
      if (c.matches('[data-slot="toast-viewport"], [data-slot="toast-portal"], section[aria-label^="Notifications"]')) continue;
      const attrs = [...c.attributes].filter((a) => !IGNORE.test(a.name)).map((a) => `${a.name}=${a.value}`).sort().join(" ");
      out += `<${c.localName} ${attrs}>${c.localName === "svg" ? "" : walk(c)}</${c.localName}>`;
    }
    return out;
  };
  const states = [];
  const start = performance.now();
  let last = start;
  const push = () => {
    const html = walk(document.body).replace(/=true(?=[ >])/g, "=").replace(/\s+/g, " ").replace(/> </g, "><").replace(/> /g, ">").replace(/ <\//g, "</");
    if (states.at(-1)?.html === html) return;
    last = performance.now();
    states.push({ at: Math.round(last - start), html });
  };
  push();
  new MutationObserver(push).observe(document.body, { subtree: true, childList: true, attributes: true, characterData: true });
  window.__stream = { states, still: () => performance.now() - last };
}

const browser = await chromium.launch();
const run = async (base) => {
  const page = await browser.newPage({ viewport: { width: 1280, height: 900 } });
  const errors = [];
  page.on("pageerror", (e) => errors.push(String(e.message)));
  await page.goto(base + name, { waitUntil: "load" });
  await page.waitForTimeout(800);
  const plays = [];
  for (const selector of clicks) {
    await page.evaluate(record);
    await page.locator(selector).filter({ visible: true }).first().click({ timeout: 5000 });
    await page.waitForFunction(() => window.__stream.still() > 2500, null, { timeout: 60000 });
    plays.push(await page.evaluate(() => window.__stream.states));
  }
  await page.close();
  return { plays, errors };
};
const [a, b] = await Promise.all([run(SHADCN), run(TEMPL)]);
await browser.close();
let fail = b.errors.length;
if (b.errors.length) console.log("FAIL errors: " + b.errors.join(" | "));
clicks.forEach((selector, i) => {
  // React renders every chunk, the browser paints only the last one of a
  // frame: a state the next one replaces at once is not on the screen.
  const painted = (states) => states.filter((s, j) => j === 0 || j === states.length - 1 || states[j + 1].at - s.at > 8);
  const [x, y] = [painted(a.plays[i]), painted(b.plays[i])];
  // A frame may be missing on either side, the order may not differ.
  // A replay that ends where it began shows its first state twice.
  const inY = new Map(y.map((s) => [s.html, []]));
  y.forEach((s) => inY.get(s.html).push(s.at));
  const shared = x.filter((s) => inY.has(s.html));
  const onlyA = x.filter((s) => !inY.has(s.html));
  const setX = new Set(x.map((s) => s.html));
  const onlyB = y.filter((s) => !setX.has(s.html));
  const drift = Math.max(0, ...shared.map((s) => Math.min(...inY.get(s.html).map((at) => Math.abs(s.at - at)))));
  const same = x.at(-1).html === y.at(-1).html;
  const ok = same && drift <= TIME_TOLERANCE && onlyA.length <= x.length * 0.1 && onlyB.length <= y.length * 0.1;
  if (!ok) fail++;
  console.log(`${ok ? "PASS" : "FAIL"} ${name} ${selector}: ${x.length}/${y.length} states, ${shared.length} shared, ${x.at(-1).at}/${y.at(-1).at} ms, drift ${drift} ms, end ${same ? "equal" : "differs"}`);
  const show = (p, q) => {
    let k = 0;
    while (k < p.length && p[k] === q[k]) k++;
    return `${p.slice(Math.max(0, k - 160), k)}>>>${p.slice(k, k + 200)}`;
  };
  if (!same) console.log(`  shadcn end: ${show(x.at(-1).html, y.at(-1).html)}\n  templ end:  ${show(y.at(-1).html, x.at(-1).html)}`);
  else if (!ok && onlyA.length) {
    const near = y.reduce((m, s) => (Math.abs(s.at - onlyA[0].at) < Math.abs(m.at - onlyA[0].at) ? s : m));
    console.log(`  only shadcn at ${onlyA[0].at} ms: ${show(onlyA[0].html, near.html)}\n  templ at ${near.at} ms: ${show(near.html, onlyA[0].html)}`);
  }
});
process.exit(fail ? 1 : 0);
