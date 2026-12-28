// Rewrites @media (prefers-reduced-motion: ...) rules across loaded stylesheets so Settings' Calm and
// Low resources modes reuse the app's existing reduced-motion blocks without a blanket animation kill
// (animations here are timers: alert fuses, note pills, help marks).

const REDUCE = /\(\s*prefers-reduced-motion\s*:\s*reduce\s*\)/gi;
const NO_PREF = /\(\s*prefers-reduced-motion\s*:\s*no-preference\s*\)/gi;
const ALWAYS = '(min-width: 0px)';
const NEVER = '(min-width: 999999px)';

/** Rewrites prefers-reduced-motion conditions so reduce always matches and no-preference never does. */
export function rewriteCondition(text: string): string {
	return text.replace(REDUCE, ALWAYS).replace(NO_PREF, NEVER);
}

export interface MediaRuleLike {
	type?: number;
	media?: { mediaText: string };
	cssRules?: ArrayLike<MediaRuleLike>;
	styleSheet?: SheetLike | null;
}

export interface SheetLike {
	cssRules: ArrayLike<MediaRuleLike>;
}

const originals = new WeakMap<object, string>();

function isMediaRule(rule: MediaRuleLike): rule is MediaRuleLike & { media: { mediaText: string } } {
	if (!rule.media || typeof rule.media.mediaText !== 'string') return false;
	// Skip CSSImportRule (type === 3), which also carries .media and .styleSheet.
	if (typeof rule.type === 'number') return rule.type === 4;
	return !('href' in rule);
}

/** Walks a rule list (including nested rules), rewriting conditions when calm is true and restoring for Auto. */
export function rewriteRules(rules: ArrayLike<MediaRuleLike>, calm: boolean): void {
	for (let i = 0; i < rules.length; i++) {
		const rule = rules[i];
		if (isMediaRule(rule)) {
			if (calm) {
				const orig = originals.get(rule);
				if (orig === undefined) {
					const cur = rule.media.mediaText;
					const next = rewriteCondition(cur);
					if (next !== cur) {
						originals.set(rule, cur);
						rule.media.mediaText = next;
					}
				} else {
					const next = rewriteCondition(orig);
					if (rule.media.mediaText !== next) rule.media.mediaText = next;
				}
			} else {
				const orig = originals.get(rule);
				if (orig !== undefined && rule.media.mediaText !== orig) {
					rule.media.mediaText = orig;
				}
			}
		}
		try {
			if (rule.cssRules && rule.cssRules.length > 0) rewriteRules(rule.cssRules, calm);
		} catch {
			// ignore inaccessible nested rules
		}
		if (rule.styleSheet) rewriteSheet(rule.styleSheet, calm);
	}
}

/** Rewrites or restores one stylesheet; cross-origin sheets (e.g. Google Fonts) throw on cssRules and are skipped. */
export function rewriteSheet(sheet: SheetLike, calm: boolean): void {
	let rules: ArrayLike<MediaRuleLike>;
	try {
		rules = sheet.cssRules;
	} catch {
		return;
	}
	rewriteRules(rules, calm);
}

let activeCalm = false;
let observer: MutationObserver | null = null;
const watchedLinks = new WeakSet<HTMLLinkElement>();

function applyAll(calm: boolean): void {
	if (typeof document === 'undefined') return;
	for (let i = 0; i < document.styleSheets.length; i++) {
		rewriteSheet(document.styleSheets[i], calm);
	}
	for (const sheet of document.adoptedStyleSheets ?? []) {
		rewriteSheet(sheet, calm);
	}
}

function watchLink(link: HTMLLinkElement): void {
	if (link.rel !== 'stylesheet') return;
	if (link.sheet) rewriteSheet(link.sheet, activeCalm);
	if (watchedLinks.has(link)) return;
	watchedLinks.add(link);
	link.addEventListener('load', () => {
		if (link.sheet) rewriteSheet(link.sheet, activeCalm);
	});
}

function handleNode(node: Node): void {
	if (node instanceof HTMLLinkElement) {
		watchLink(node);
	} else if (node instanceof HTMLStyleElement) {
		if (node.sheet) rewriteSheet(node.sheet, activeCalm);
	}
}

function ensureObserver(): void {
	if (observer || typeof document === 'undefined' || !document.head || typeof MutationObserver === 'undefined') return;
	for (const link of document.head.querySelectorAll<HTMLLinkElement>('link[rel="stylesheet"]')) {
		watchLink(link);
	}
	observer = new MutationObserver((mutations) => {
		for (const m of mutations) {
			if (m.type === 'childList') {
				for (const node of m.addedNodes) handleNode(node);
				if (m.target instanceof HTMLStyleElement && m.target.sheet) {
					rewriteSheet(m.target.sheet, activeCalm);
				}
			} else if (m.type === 'characterData') {
				const parent = m.target.parentNode;
				if (parent instanceof HTMLStyleElement && parent.sheet) {
					rewriteSheet(parent.sheet, activeCalm);
				}
			}
		}
	});
	observer.observe(document.head, { childList: true, subtree: true, characterData: true });
}

/** Turns CSS calm rewriting on (Calm / Low resources) or restores original media conditions (Auto). */
export function setCalmCss(calm: boolean): void {
	activeCalm = calm;
	if (typeof document === 'undefined') return;
	if (calm) ensureObserver();
	applyAll(calm);
}
