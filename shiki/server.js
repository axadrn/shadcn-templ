// shiki-highlighter/server.js
import express from "express";
import { createHighlighter } from "shiki";
import { createJavaScriptRegexEngine } from "shiki/engine/javascript";

// --- Konfiguration ---
const PORT = process.env.PORT || 3000; // Port für den Service
// Dual theme like shadcn (source.config.ts): vesper dark, github light.
const THEMES = { light: "github-light-default", dark: "github-dark-default" };
const LANGUAGES = [
  "templ",
  "go",
  "html",
  "css",
  "javascript",
  "js",
  "typescript",
  "ts",
  "json",
  "yaml",
  "bash",
  "shell",
  "markdown",
  "sql",
  "dockerfile",
  "python",
  "diff",
]; // Add more languages as needed
// The code-block examples: themes and languages of shadcn's lib/highlighter.
const CODE_BLOCK_THEMES = { light: "github-light", dark: "github-dark" };
const CODE_BLOCK_LANGUAGES = [
  "go",
  "templ",
  "shellscript",
  "css",
  "diff",
  "html",
  "javascript",
  "json",
  "jsx",
  "markdown",
  "python",
  "sql",
  "tsx",
  "typescript",
  "yaml",
];
const CODE_BLOCK_ALIASES = {
  bash: "shellscript",
  js: "javascript",
  md: "markdown",
  py: "python",
  sh: "shellscript",
  shell: "shellscript",
  ts: "typescript",
  yml: "yaml",
  zsh: "shellscript",
};
// --- Ende Konfiguration ---

const app = express();
// Middleware zum Parsen von JSON-Request-Bodies
app.use(express.json({ limit: "10mb" })); // Increase limit for potentially large code blocks

let highlighter;
let codeBlockHighlighter;
let isHighlighterReady = false;

// Endpoint to check if the highlighter is ready
app.get("/healthz", (req, res) => {
  if (isHighlighterReady && highlighter) {
    res.status(200).send("OK");
  } else {
    res.status(503).send("Service Unavailable: Highlighter not ready");
  }
});

// Highlight Endpoint
// Positions of every highlight word occurrence as shiki decorations.
function wordDecorations(code, words) {
  if (!words || !words.length) return [];
  const decorations = [];
  const lines = code.split("\n");
  for (const word of words) {
    lines.forEach((lineText, lineIndex) => {
      let from = 0;
      while (true) {
        const at = lineText.indexOf(word, from);
        if (at === -1) break;
        decorations.push({
          start: { line: lineIndex, character: at },
          end: { line: lineIndex, character: at + word.length },
          properties: { "data-highlighted-chars": "" },
        });
        from = at + word.length;
      }
    });
  }
  return decorations;
}

app.post("/highlight", async (req, res) => {
  if (!isHighlighterReady || !highlighter) {
    console.warn("Highlight request received before highlighter was ready.");
    return res
      .status(503)
      .send("Highlighter service starting, please try again shortly.");
  }

  const { code, lang = "templ", highlightLines = [], highlightWords = [] } = req.body;

  if (typeof code !== "string") {
    return res
      .status(400)
      .send('Missing or invalid "code" field in request body.');
  }

  // Determine the language to use, falling back to 'text' if unsupported
  const effectiveLang = LANGUAGES.includes(lang) ? lang : "text";
  if (effectiveLang === "text" && lang !== "text") {
    console.warn(
      `Unsupported language requested: "${lang}". Falling back to plain text.`
    );
  }

  try {
    // console.log(`Highlighting ${code.length} chars, lang: ${effectiveLang}`);
    let html = await highlighter.codeToHtml(code, {
      lang: effectiveLang,
      themes: THEMES,
      defaultColor: "light",
      // rehype-pretty-code pendant: {4-6} line and /word/ char highlights
      // from the markdown fence meta.
      transformers: [
        {
          line(node, line) {
            // rehype-pretty-code keeps empty lines visible by giving them
            // a single space child.
            if (node.children.length === 0) {
              node.children = [{ type: "text", value: " " }];
            }
            if (highlightLines.includes(line)) node.properties["data-highlighted-line"] = "";
          },
        },
      ],
      decorations: wordDecorations(code, highlightWords),
    });
    // Newlines between the line spans break display:grid (anonymous items);
    // rehype-pretty-code strips them the same way.
    html = html.replaceAll("\n", "");
    // logInfo(`Sending response for lang: ${lang}`);
    res.status(200).type("text/html").send(html);
  } catch (error) {
    console.error(`Error highlighting code (lang: ${effectiveLang}): ${error}`);
    // Attempt to send plain text version as fallback on error
    try {
      const fallbackHtml = await highlighter.codeToHtml(code, {
        lang: "text",
        themes: THEMES,
        defaultColor: "light",
      });
      console.warn(
        `Highlighting failed for lang "${effectiveLang}", sending plain text fallback.`
      );
      res.status(200).type("text/html").send(fallbackHtml);
    } catch (fallbackError) {
      console.error(
        `Error during fallback plain text highlighting: ${fallbackError}`
      );
      res
        .status(500)
        .send("Internal Server Error during highlighting process.");
    }
  }
});

function escapeHtml(text) {
  return text.replace(/&/g, "&amp;").replace(/</g, "&lt;").replace(/>/g, "&gt;");
}

// shadcn's highlightCode: one HTML string per line, each token a span with
// its two colors. With cuts, the lengths of the code at each step of a
// stream, tails holds the last line of every step as useHighlightedCode
// renders it while it is still being written.
app.post("/lines", (req, res) => {
  if (!isHighlighterReady) return res.status(503).send("Highlighter service starting.");
  const { code, lang, cuts = [] } = req.body;
  if (typeof code !== "string") return res.status(400).send('Missing "code".');
  const name = CODE_BLOCK_ALIASES[lang] ?? lang;
  if (name !== "ansi" && !CODE_BLOCK_LANGUAGES.includes(name)) return res.status(400).send(`Unsupported language: ${lang}`);

  const tokenize = (text, grammarState) =>
    codeBlockHighlighter.codeToTokens(text, {
      lang: name,
      themes: CODE_BLOCK_THEMES,
      defaultColor: false,
      grammarState,
    }).tokens;
  const highlight = (text, state) => {
    const lines = name === "ansi" ? text.split("\n").flatMap((line) => tokenize(line)) : tokenize(text, state);
    return {
      state: name === "ansi" ? undefined : codeBlockHighlighter.getLastGrammarState(lines),
      lines: lines.map((line) =>
        line
          .map((token) => {
            const style = Object.entries(token.htmlStyle).map(([k, v]) => `${k}:${v}`).join(";");
            return `<span style="${escapeHtml(style)}" class="text-(--shiki-light) dark:text-(--shiki-dark)">${escapeHtml(token.content)}</span>`;
          })
          .join(""),
      ),
    };
  };
  const tails = cuts.map((cut) => {
    const text = code.slice(0, cut);
    const end = text.lastIndexOf("\n") + 1;
    const state = end > 0 ? highlight(text.slice(0, end - 1)).state : undefined;
    return highlight(text.slice(end), state).lines[0] ?? "";
  });
  res.json({ lines: highlight(code).lines, tails });
});

function getTimestamp() {
  const now = new Date();
  return now.toLocaleString("sv-SE", { hour12: false }).replace(/-/g, "/");
}

function logInfo(...args) {
  console.log(`${getTimestamp()} INFO:`, ...args);
}

function logError(...args) {
  console.error(`${getTimestamp()} ERROR:`, ...args);
}

// Server starten und Shiki initialisieren
const startServer = async () => {
  try {
    logInfo("Initializing Shiki highlighter...");
    highlighter = await createHighlighter({
      themes: Object.values(THEMES),
      langs: LANGUAGES,
    });
    codeBlockHighlighter = await createHighlighter({
      themes: Object.values(CODE_BLOCK_THEMES),
      langs: CODE_BLOCK_LANGUAGES,
      engine: createJavaScriptRegexEngine({ forgiving: true }),
    });
    isHighlighterReady = true;
    logInfo("Shiki highlighter initialized.");

    app.listen(PORT, () => {
      logInfo(`Shiki highlighter service listening on port ${PORT}`);
    });
  } catch (error) {
    logError("FATAL: Failed to initialize Shiki:", error);
    // Exit if Shiki cannot be initialized, as the service is useless otherwise
    process.exit(1);
  }
};

startServer();
