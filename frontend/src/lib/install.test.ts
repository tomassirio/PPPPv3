import assert from 'node:assert/strict';
import test from 'node:test';
import { installWay } from './install.ts';

test('installWay: the dialog where there is one, else the way by hand, else nothing', () => {
	const android = { touch: true, installed: false, canPrompt: false, ua: 'Mozilla/5.0 (Linux; Android 16; Pixel 10)', touchPoints: 5 };
	const ipad = { ...android, ua: 'Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7)' };
	assert.equal(installWay({ ...android, canPrompt: true }), 'prompt');
	assert.equal(installWay(android), 'menu');
	assert.equal(installWay({ ...android, ua: 'Mozilla/5.0 (iPhone; CPU iPhone OS 19_0 like Mac OS X)' }), 'share');
	assert.equal(installWay(ipad), 'share');
	assert.equal(installWay({ ...android, canPrompt: true, installed: true }), 'prompt'); // a browser in full screen
	assert.equal(installWay({ ...android, installed: true }), null);
	assert.equal(installWay({ ...ipad, touch: false, touchPoints: 0 }), null);
});
