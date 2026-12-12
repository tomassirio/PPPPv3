import type { Mode } from "./api.ts";

// The play modes, for /mode and Settings. Nuzlocke's rules and every mode's points come later.
export const modes: { id: Mode; name: string; start: string; text: string }[] =
  [
    {
      id: "rookie",
      name: "Rookie",
      start: "Start as a Rookie",
      text: "What now? shows up when you are stuck, and battle advice beside the screen.",
    },
    {
      id: "experienced",
      name: "Experienced",
      start: "Start as Experienced",
      text: "Just the game. What now? and advice are in the menu if you want them.",
    },
    {
      id: "nuzlocke",
      name: "Ultra Super Omega Archi Big-D Never Taxi Trainer",
      start: "Start as a Never Taxi Trainer",
      text: "Nuzlocke: one catch per route, and a Pokémon that faints is gone for good. The rules arrive soon; until then it plays like Experienced.",
    },
  ];
