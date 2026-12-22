// What Cinder and Reef say in the daily report (2026-12-22-host-voices-design.md). Each host has their
// own lines for the same moment: Cinder is short and loud and takes it personally; Reef is dry, never
// in a hurry, and teases. One idea a line, about a dozen words; the numbers are chips on the panel.
// Never name what the report does not know (a "third loss in a row"). Two or more variants a moment:
// the day picks, so two reports in a row never open the same.
import type { Host } from './report.ts';

/** Zone names as they are said, and how many: "Route 104 is", "Route 104 and Route 110 are". */
export type Named = { text: string; many: boolean };
const is = (z: Named) => (z.many ? 'are' : 'is');
const it = (z: Named) => (z.many ? 'them' : 'it');

type Script = {
	// Your night, said by your side's host
	title: (t: string) => string[];
	tookPart: (z: Named) => string[];
	first: string[];
	up: string[];
	down: string[];
	points: string[];
	// The war: the side ahead opens...
	turned: string[];
	landslide: string[];
	narrow: string[];
	ahead: string[];
	// ...and the other answers
	lost: (z: Named) => string[];
	gained: (z: Named) => string[];
	close: (z: string) => string[];
	behind: string[];
	// One thing to do today: a zone the other side barely holds, or one of ours about to fall
	attack: (z: string) => string[];
	defend: (z: string) => string[];
	// People
	caught: (who: string, mon: string) => string[];
	hello: (who: string) => string[];
	mvp: (who: string) => string[];
	// The reward
	reward: (what: string) => string[];
	streak: (days: number) => string[];
	pack: string[];
	// A season's first day
	open: (n: number) => string[];
	rival: string[];
	jackpot: (z: Named) => string[];
	prizeTease: string[];
	// A season's end
	over: (n: number) => string[];
	mvps: (who: string) => string[];
	won: (n: number) => string[];
	beaten: string[];
	next: (n: number) => string[];
	grand: string[];
	shared: string[];
	prize: (what: string) => string[];
	missed: (what: string) => string[];
	restart: (n: number) => string[];
	farewell: string[];
};

export const script: Record<Host, Script> = {
	cinder: {
		title: (t) => [`${t}. That's YOU now. Say it loud!`, `They call you ${t} now. About TIME!`],
		tookPart: (z) => [`${z.text} ${is(z)} OURS. And you helped take ${it(z)}!`, `We took ${z.text}, and YOU were in on it!`, `${z.text}? Ours! I saw you in there!`],
		first: ['Number one. NUMBER ONE! I knew you first!', 'Look down. That is everybody else.'],
		up: ["You're climbing! Don't you dare look down!", 'Up the board you go. I want you at the TOP!'],
		down: ['Somebody passed you. Tell me that makes you angry!', "You slipped on the board. I'm not mad. I'm FURIOUS."],
		points: ["You showed up. You fought. That's my kind of trainer!", 'Good work out there. Tomorrow, DOUBLE it!', 'I saw you putting in the work. Reef saw it too.'],
		turned: ["We're back in FRONT! Did you see that? DID YOU?", 'Remember when Reef was ahead? Me neither!'],
		landslide: ["Look at that map. So much RED. I could cry.", "This isn't a war anymore. It's a barbecue!"],
		narrow: ["We're ahead! Barely! It COUNTS!", 'One bad night and they catch us. So NO bad nights!'],
		ahead: ["We're winning! Say it with me! WE'RE WINNING!", 'More zones than you, Reef. Count them. Slowly.', 'Another night, and Magma is on TOP!'],
		lost: (z) => [`They took ${z.text}. I'm fine. I'm FINE.`, `${z.text}, GONE?! We want ${it(z)} back. Today!`, `Who left ${z.text} alone?! WHO?`],
		gained: (z) => [`Laugh now. We just took ${z.text}!`, `Yeah? Well, ${z.text} ${is(z)} RED now!`],
		close: (z) => [`${z} came down to THIS much!`, `Did you see ${z}? I couldn't breathe!`],
		behind: ['One good night. That is all we need!', "Keep smiling, Reef. We're coming."],
		attack: (z) => [`${z}. They're barely holding it. GO!`, `You want to hurt them? ${z}. Today!`, `One push and ${z} is ours. Push!`],
		defend: (z) => [`They're coming for ${z}. Get over there!`, `${z} is about to fall. NOT on my watch!`],
		caught: (who, mon) => [`${who} caught the FIRST ${mon} of all of us!`, `First ${mon} on the whole server! ${who}, you LEGEND!`],
		hello: (who) => [`Say hi to ${who}! LOUDER!`, `Fresh faces: ${who}! Let's see what you've got!`],
		mvp: (who) => [`Everybody thank ${who}. That was a one-trainer FIRE!`, `${who} carried us last night. CARRIED us!`],
		reward: (what) => [`${what}. You earned it, now USE it!`, `For you: ${what}! Go make some noise!`, `Catch! ${what}!`],
		streak: (days) => [`${days} days straight?! You're UNSTOPPABLE. Take a little extra!`, `${days} days straight and still burning! That's worth a bonus!`],
		pack: ['Grand Champion, your legends are getting bored. Pick a pack!'],
		open: (n) => [`Season ${n}! The map is EMPTY. Let's paint it RED!`, `Season ${n} starts NOW! What are you still doing here?!`],
		rival: ["Cute speech, Reef. We'll be on Route 101 already.", "Blue? On MY fresh map? We'll see about that!"],
		jackpot: (z) => [`And I want ${z.text}. ×10 this season. TEN!`],
		prizeTease: ['Win this one and a legend comes home with you. Guess who!'],
		over: (n) => [`STOP! Hands off the map! Season ${n} is over!`, `That's it! Season ${n} is DONE!`],
		mvps: (who) => [`Now make some noise for ${who}!`],
		won: (n) => [`WE WON! Season ${n} is Magma's! I'm not crying, YOU'RE crying!`, `Season ${n} goes to Magma! Burn it into the history books!`],
		beaten: ["I'm not crying. There's ash in my eye.", 'Fine. Take it. I will remember this.'],
		next: (n) => [`Season ${n}, Reef. I'm coming for you.`],
		grand: ['Magma is Grand Champion! GRAND! CHAMPION!'],
		shared: ['We SHARE the Grand Champion crown?! ...I get the front half.'],
		prize: (what) => [`And this is for you: ${what}! You EARNED it!`],
		missed: (what) => [`You missed some prizes! ${what}. All yours!`],
		restart: (n) => [`Season ${n} starts now. The map is empty. GO GO GO!`],
		farewell: ['What a war. See you in the Hall of Fame, all of you!']
	},
	reef: {
		title: (t) => [`${t}, huh? Suits you.`, `New name on your card: ${t}. Nice.`],
		tookPart: (z) => [`${z.text} ${is(z)} ours, and you helped. Smooth.`, `You helped take ${z.text}. Barely made a splash.`, `We picked up ${z.text}. I saw you out there.`],
		first: ["You're number one. Act like you meant to.", 'Top of the board. Nice view, yeah?'],
		up: ["You're moving up the board. No rush. But nice.", "Floating up the ranks. That's how it's done."],
		down: ['Somebody paddled past you. It happens.', 'You slid down the board a bit. Tide goes out, tide comes in.'],
		points: ['You put in the work. Respect.', 'Solid night. The sea noticed.', 'Not bad out there. Not bad at all.'],
		turned: ['Tide turned. Told you it would.', "And just like that, we're in front."],
		landslide: ["That's a lot of blue. Should I feel bad? I don't.", "At this point we're basically an ocean."],
		narrow: ["We're ahead by a hair. A wet one.", 'Close one. Still counts.'],
		ahead: ["We're ahead. Don't make it weird, Cinder.", 'More zones for us. Lovely night.', "Aqua's in front. I'd cheer, but I'm lying down."],
		lost: (z) => [`We lost ${z.text}. Not cool.`, `${z.text} slipped away. We'll surf ${it(z)} back.`, `Oh, you took ${z.text}? Cute. Keep ${it(z)} warm.`],
		gained: (z) => [`Enjoy it. We picked up ${z.text} while you were shouting.`, `Sure. ${z.text} ${is(z)} blue now, though.`],
		close: (z) => [`${z} was close. Real close.`, `You were sweating over ${z}. I saw.`],
		behind: ['Plenty of sea left, Cinder.', "Enjoy the view. We're not in a hurry."],
		attack: (z) => [`${z} is hanging by a thread. Go pull it.`, `If you're out today, try ${z}. They barely have it.`, `One good wave and ${z} is ours.`],
		defend: (z) => [`${z} is wobbling. Go stand on it.`, `Keep an eye on ${z}, yeah? They want it.`],
		caught: (who, mon) => [`${who} caught the first ${mon} anybody's seen. Casual.`, `First ${mon} on the server goes to ${who}. Wild.`],
		hello: (who) => [`New faces: ${who}. Be nice.`, `${who} just washed ashore. Say hi.`],
		mvp: (who) => [`${who} did the heavy lifting. Cheers.`, `Big wave last night, and ${who} was riding it.`],
		reward: (what) => [`${what}. On the house.`, `Little something for you: ${what}.`, `This washed up with your name on it: ${what}.`],
		streak: (days) => [`${days} days straight? Respect. Here's a bit extra.`, `${days} days straight. That deserves a bonus.`],
		pack: ["Grand Champion, your legends are still waiting. Pick a pack, they're getting seasick."],
		open: (n) => [`Season ${n}. Clean map, fresh water. Let's go.`, `Season ${n} just opened. Last one in is a Slugma.`],
		rival: ["Red clashes with everything, Cinder. We'll fix the map.", 'Shout all you like. The tide starts at zero too.'],
		jackpot: (z) => [`Psst. ${z.text} ${is(z)} worth ×10 this season.`],
		prizeTease: ['Win this one and a legend swims home with you. Guess who.'],
		over: (n) => [`And that's Season ${n}. Everybody breathe.`, `Boards down. Season ${n} is over.`],
		mvps: (who) => [`Credit where it's due: ${who}.`],
		won: (n) => [`Season ${n} goes to Aqua. I might even stand up for this.`, `Aqua takes Season ${n}. Smooth sailing.`],
		beaten: ['Fair play. Enjoy it while it lasts.', "Well. That's a lot of red."],
		next: (n) => [`Season ${n} is ours, though. No hurry.`],
		grand: ['Aqua is Grand Champion. Yeah. That just happened.'],
		shared: ['We share the Grand Champion crown. Cinder, stop pulling.'],
		prize: (what) => [`This one's yours: ${what}. You earned it.`],
		missed: (what) => [`Found your prizes from before: ${what}.`],
		restart: (n) => [`Season ${n} starts now. Empty map. Paddle out.`],
		farewell: ['Good war, everyone. See you in the Hall of Fame.']
	}
};

/** A night or a season nobody won. Cinder opens, Reef answers. */
export const draw = {
	night: ["A TIE?! I can't work like this!", 'Dead even. I hate it. I HATE it!'],
	calm: ["Breathe, Cinder. We've got all day.", 'Even is fine. Even is peaceful.'],
	season: ['A DRAW?! A whole season, for a DRAW?!'],
	prized: ['Dead even. So everyone who fought gets a Master Ball.'],
	bare: ['Dead even. Nobody gets the crown. Weirdly peaceful.']
};
