// Plays the scripted examples of internal/ai (Demo). The server rendered every
// state, this applies the difference between two of them the way React applies
// a render: an element that is in both keeps its node, its focus and whatever
// a component script did to it, only what the view changed is written.
(function () {
  "use strict";

  const COLLAPSIBLE = '[data-slot$="collapsible"]';
  const PANEL = '[data-slot$="collapsible-content"]';
  const demos = new WeakMap();

  const parse = (html) => {
    const template = document.createElement("template");
    template.innerHTML = html;
    return template.content;
  };
  const tokens = (html) => html.match(/<(?:"[^"]*"|[^">])*>|[^<]+/g) || [];
  const kids = (node) => [...node.childNodes].filter((n) => n.nodeType === 1 || n.nodeType === 3);
  const key = (node) => node.getAttribute("data-templ-key") || node.id;
  const same = (a, b) =>
    a.nodeType === b.nodeType &&
    (a.nodeType === 3 ||
      (a.localName === b.localName &&
        // A component script may give an element of the page an id.
        (key(a) === key(b) || (!key(a) && b.id.startsWith("templ-portal-"))) &&
        a.getAttribute("data-slot") === b.getAttribute("data-slot")));

  // The open state of a collapsible belongs to its script: a controlled one
  // gets a new state through setOpen, an uncontrolled one keeps its own.
  function isOwned(node, name) {
    if (node.matches(COLLAPSIBLE)) return name === "data-open" || name === "data-closed";
    if (node.matches(PANEL)) return name === "data-open" || name === "data-closed" || name === "hidden";
    return (
      node.matches('[data-slot$="collapsible-trigger"][data-templ-controls]') &&
      (name === "aria-expanded" || name === "data-panel-open" || name === "aria-controls")
    );
  }

  function createDemo(script) {
    const root = script.previousElementSibling;
    const [initial, ...records] = script.textContent.split("\x1d");
    const plays = new Map();
    let steps = null;
    for (const record of records) {
      const [kind, ...fields] = record.split("\x1f");
      if (kind === "play") {
        steps = [];
        plays.set(fields[0] + " " + fields[1], { target: fields[2], steps });
      } else {
        steps.push([kind, ...fields]);
      }
    }

    const demo = { state: "0", playing: false, play };
    let list = tokens(initial);
    let current = parse(initial);
    // The element in the page for a node of the current state.
    const live = new WeakMap();

    function adopt(node, element) {
      live.set(node, element);
      if (node.nodeType !== 1) return;
      demos.set(element, demo);
      if (node.localName === "template") return;
      // A portaled part left its place for the body before this ran.
      const portaled = [...document.body.children].filter((n) => n._templPortalOwner === element);
      const candidates = [...kids(element), ...portaled];
      let from = 0;
      for (const child of kids(node)) {
        const at = candidates.findIndex((c, i) => i >= from && same(child, c));
        if (at < 0) continue;
        adopt(child, candidates[at]);
        from = at + 1;
      }
    }

    function patchAttributes(prev, next, element) {
      for (const name of new Set([...prev.getAttributeNames(), ...next.getAttributeNames()])) {
        const value = next.getAttribute(name);
        if (prev.getAttribute(name) === value || isOwned(next, name)) continue;
        if (value === null) element.removeAttribute(name);
        else element.setAttribute(name, value);
      }
    }

    function patch(prev, next) {
      const element = live.get(prev);
      if (!element) return;
      live.set(next, element);
      if (next.nodeType === 3) {
        if (prev.nodeValue !== next.nodeValue) element.nodeValue = next.nodeValue;
        return;
      }
      patchAttributes(prev, next, element);
      if (next.localName === "template") {
        if (prev.innerHTML !== next.innerHTML) element.innerHTML = next.innerHTML;
        return;
      }
      patchChildren(prev, next, element);
      if (!next.matches(COLLAPSIBLE + "[data-templ-open]") || element._templDemoToggled) return;
      const open = next.hasAttribute("data-open");
      if (open !== element.hasAttribute("data-open")) window.templ.collapsible.setOpen(element, open);
    }

    function patchChildren(prev, next, element) {
      const before = kids(prev);
      const after = kids(next);
      const pairs = new Map();
      let from = 0;
      for (const node of after) {
        const at = before.findIndex((b, i) => i >= from && same(b, node));
        if (at < 0) continue;
        pairs.set(node, before[at]);
        from = at + 1;
      }
      const kept = new Set(pairs.values());
      for (const node of before) if (!kept.has(node)) live.get(node)?.remove();
      let last = null;
      for (const node of after) {
        if (pairs.has(node)) {
          patch(pairs.get(node), node);
        } else {
          const created = document.importNode(node, true);
          if (last) last.after(created);
          else element.prepend(created);
          adopt(node, created);
        }
        last = live.get(node) || last;
      }
    }

    function apply([kind, , at, ...rest]) {
      const start = Number(at);
      if (kind === "+") list[start] += rest[0];
      else list.splice(start, Number(rest[0]), ...tokens(rest[1]));
      const next = parse(list.join(""));
      patch(current.firstElementChild, next.firstElementChild);
      current = next;
    }

    function play(action) {
      const run = plays.get(demo.state + " " + action);
      if (demo.playing || !run) return;
      demo.playing = true;
      let index = 0;
      let fired = performance.now();
      const step = () => {
        // The pauses add up like the transport's: one ends, the next starts.
        // It starts before React renders, so the time apply took is part of it.
        while (index < run.steps.length) {
          const delay = Number(run.steps[index][1]);
          if (delay > 0 && step.waited !== index) {
            step.waited = index;
            setTimeout(() => {
              fired = performance.now();
              step();
            }, Math.ceil(delay - (performance.now() - fired)));
            return;
          }
          if (!script.isConnected) return;
          apply(run.steps[index]);
          index += 1;
          // React commits every state: the component scripts see what this one
          // mounted before the next changes it, and nothing is painted between.
          if (index < run.steps.length) return queueMicrotask(step);
        }
        demo.playing = false;
        demo.state = run.target;
        root.dispatchEvent(new CustomEvent("ai-demo-end", { bubbles: true }));
      };
      step();
    }

    adopt(current.firstElementChild, root);
    play(script.getAttribute("data-templ-demo-play"));
  }

  function run(e, element) {
    const demo = element && demos.get(element);
    if (!demo) return;
    if (e.type === "submit") e.preventDefault();
    demo.play(element.getAttribute("data-templ-action"));
  }

  document.addEventListener("click", (e) => {
    const element = e.target instanceof Element && e.target.closest("[data-templ-action]");
    if (element && element.localName !== "form" && !element.disabled) run(e, element);
  });
  document.addEventListener("submit", (e) => {
    if (e.target.matches("[data-templ-action]")) run(e, e.target);
  });

  // A controlled collapsible in a demo follows its state until the person
  // toggles it, shadcn's open ?? running.
  document.addEventListener("collapsible-open-change", (e) => {
    if (!demos.has(e.target) || !e.target.hasAttribute("data-templ-open")) return;
    e.target._templDemoToggled = true;
    window.templ.collapsible.setOpen(e.target, e.detail.open);
  });

  window.templ.lifecycle.register("script[data-templ-demo]", { init: createDemo });
})();
