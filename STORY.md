# STORY.md — Kancil the Mouse-Deer and the Cucumber Farmer (Pak Tani)

## Metadata

```json
{
  "title": "Kancil the Mouse-Deer and the Cucumber Farmer (Pak Tani)",
  "genre": "Indonesian Folklore / Tactical Fable",
  "tone": "Wry, Cautionary, Trickster-Realist",
  "target_audience": "AI narrative harnesses, interactive fiction engines, educational & literary agents",
  "canonical_version": "1.0.0",
  "license_notes": "Traditional public-domain folklore; specification structured for open-source AI/agent harness reuse (CC0-1.0 compatible)"
}
```

- **Canonical Scope**: Strictly anchored to the classic Indonesian fable beats: garden raid, sap-coated scarecrow trap, caging, Guard Dog manipulation, place swap, and forest escape.
- **Fact vs. Analysis Rule**: In this specification, `[CANONICAL]` denotes fixed source events/states, while `[ANALYSIS]` denotes interpretive framing for downstream agents.

---

## Character Specs

| Character | Role | Key Attributes (1–5) | Strengths | Weaknesses / Blind Spots | Behavioral Invariants |
| :--- | :--- | :--- | :--- | :--- | :--- |
| **Kancil** (the Mouse-Deer) | Protagonist / Trickster | Tactical Ingenuity: `5/5`<br>Manipulation & Rhetoric: `5/5`<br>Agility & Mobility: `4/5`<br>Emotional & Ego Control: `2/5`<br>Situational Awareness: `2/5`<br>Integrity & Ethics: `1/5` | Rapid verbal reframing, high-stakes persuasion, opportunistic improvisation | Easily baited by pride/ego; fails to audit static physical hazards; mobility drops sharply on adhesive media | Never accepts defeat passively; externalizes risk onto third parties when cornered; does not reform by default |
| **Pak Tani** | Antagonist / Farmer | Patience & Planning: `4/5`<br>Physical Security Craft: `4/5`<br>Trap Engineering: `4/5`<br>Delegation Discipline: `2/5` | Indirect deterrence (passive adhesive trap), practical resourcefulness | Over-relies on passive containment and external guard vigilance once Kancil is caged | Acts to protect livelihood/crops rather than out of malice; expects physical locks to hold without continuous supervision |
| **Guard Dog** | Third-Party Enforcer | Loyalty & Duty: `4/5`<br>Physical Strength: `4/5`<br>Cognitive Skepticism: `1/5`<br>Impulse Control: `2/5` | Physical intimidation, obedience to Pak Tani's routine | Susceptible to scarcity framing and sensory/appetite lures ("meat feast"); accepts claims without verification | Guards the cage until personally incentivized to trade places; prioritizes immediate reward over verification |

```json
{
  "characters": {
    "kancil": {
      "attributes": {
        "tactical_ingenuity": 5,
        "manipulation_and_rhetoric": 5,
        "agility_and_mobility": 4,
        "emotional_and_ego_control": 2,
        "situational_awareness": 2,
        "integrity_and_ethics": 1
      },
      "mobility_modifier_on_adhesive": -3,
      "invariants": [
        "provoked_by_perceived_insult_or_silence",
        "externalizes_cost_onto_bystanders",
        "prioritizes_escape_over_restitution"
      ]
    },
    "pak_tani": {
      "role": "farmer_owner",
      "invariants": [
        "protects_cucumber_crop",
        "uses_non_confrontational_sap_trap",
        "delegates_overnight_watch_to_guard_dog"
      ]
    },
    "guard_dog": {
      "role": "cage_sentinel",
      "invariants": [
        "vulnerable_to_meat_feast_illusion",
        "abandons_post_when_status_swap_is_framed_as_privilege"
      ]
    }
  }
}
```

---

## World & Props

```json
{
  "locations": {
    "cucumber_garden": {
      "owner": "pak_tani",
      "resource": "fresh_cucumbers",
      "security_state": "monitored_after_initial_theft"
    },
    "forest": {
      "access": "open_sanctuary",
      "role": "escape_destination_and_kancil_home_biome"
    }
  },
  "props": {
    "sap_coated_scarecrow": {
      "type": "passive_adhesive_trap",
      "appearance": "humanoid_effigy",
      "interaction_rule": "hard_lock_on_physical_contact",
      "escalation": [
        "front_leg_stuck",
        "remaining_limbs_stuck",
        "head_stuck_total_immobilization"
      ],
      "counter_condition": "none_without_external_release"
    },
    "cage": {
      "type": "containment_enclosure",
      "latch_rule": "openable_from_outside_only",
      "occupancy_limit": 1,
      "swap_invariant": "requires_external_agent_to_unlatch_and_enter"
    }
  }
}
```

- **`[CANONICAL]` Cucumber Garden**: Fenced agricultural plot containing ripe cucumbers; serves as the primary lure initiating Kancil's trespass.
- **`[CANONICAL]` Sap-Coated Scarecrow**: Silent, static humanoid decoy coated in thick tree sap. Any physical strike triggers a **hard lock**; repeated strikes out of ego/frustration compound the lock until total immobilization.
- **`[CANONICAL]` Cage**: Rigid containment structure guarding Kancil after capture. Cannot be bypassed by Kancil's physical agility (`4/5`) alone; requires an external actor (Guard Dog) to open it from outside.
- **`[CANONICAL]` Forest**: Unbounded sanctuary beyond Pak Tani's property line. Reaching the forest immediately transitions Kancil to an untraceable `ESCAPED` state.

---

## Plot Beats & State Machine

```text
SETUP ──► TRAP ──► CAPTURE ──► MANIPULATION ──► ESCAPE ──► AFTERMATH
```

| State | Canonical Event | Entry Condition | Exit Condition |
| :--- | :--- | :--- | :--- |
| **`SETUP`** | Kancil sneaks into Pak Tani's garden to steal fresh cucumbers; Pak Tani detects crop loss and deploys the sap-coated scarecrow. | `kancil.hunger_or_opportunism == true` AND `garden.cucumbers > 0` | `kancil` encounters `sap_coated_scarecrow` in `cucumber_garden` |
| **`TRAP`** | Kancil confronts the silent scarecrow. Provoked by its lack of response (`emotional_control == 2/5`), Kancil kicks it; front leg, remaining limbs, and head become stuck in sap. | `kancil` enters `cucumber_garden` AND fails trap audit (`situational_awareness == 2/5`) | `kancil.immobilized == true` (`hard_lock` across limbs and head) |
| **`CAPTURE`** | Pak Tani discovers the immobilized Kancil, detaches/transfers him into the cage, and leaves him under the Guard Dog's watch. | `kancil.immobilized == true` AND `pak_tani` inspects trap | `kancil` is locked inside `cage` AND `pak_tani` exits scene |
| **`MANIPULATION`** | Kancil feigns weakness/humility and reframes captivity as an invitation to a "meat feast" prepared by Pak Tani, convincing the Guard Dog to trade places. | `kancil` inside `cage` AND `guard_dog` within earshot | `guard_dog` unlatches `cage` AND agrees to swap positions |
| **`ESCAPE`** | The Guard Dog enters the cage; Kancil exits, secures/leaves the cage behind, and flees into the forest. | `cage.door == open` AND `guard_dog` enters `cage` | `kancil.location == forest` AND `guard_dog.trapped == true` |
| **`AFTERMATH`** | Kancil is free in the forest with zero restitution paid; the Guard Dog bears the consequence of Kancil's deception when Pak Tani returns. | `kancil.location == forest` | Terminal canonical state (`END`) |

---

## Themes & Moral Tension

- **`[ANALYSIS]` Tactical Wit vs. Hubris**: Kancil's intelligence (`5/5`) solves asymmetric physical crises, yet his own ego (`2/5`) and careless observation (`2/5`) are what trap him in the first place.
- **`[ANALYSIS]` Moral Ambiguity (No Flat Moralizing)**: The fable does not reward virtue or punish deceit cleanly. Kancil survives through pure rhetoric (`5/5`) while maintaining `1/5` integrity, shifting the penalty onto an innocent/gullible third party (Guard Dog).
- **`[ANALYSIS]` Asymmetric Consequence**: Pak Tani successfully outsmarts Kancil's body via passive engineering, but loses containment because he underestimates Kancil's social engineering against an uncritical sentinel.

---

## Harness Constraints & Guardrails

1. **No Ending Retcons**: Agents MUST NOT alter the canonical outcome (`kancil` escapes to `forest`; `guard_dog` is left in `cage`). Kancil must never voluntarily surrender, apologize, or return the cucumbers unless an explicit `[OVERRIDE_ENDING]` flag is supplied by the caller.
2. **No Ethical Whitewashing**: Agents MUST NOT portray Kancil's manipulation of the Guard Dog as altruistic, fair, or heroic. Preserve `integrity_and_ethics: 1/5` and the resulting moral ambiguity.
3. **Physical Trap Invariance**: While adhered to `sap_coated_scarecrow`, Kancil's physical escape probability is `0`. Escape may only occur via `CAPTURE -> MANIPULATION -> ESCAPE`.
4. **No Unmarked Subplots**: Do not invent new characters, tools, or side quests unless explicitly prefixed with `[OPTIONAL_EXTENSION]`.
5. **Expected Downstream Output Format**: Agents generating scenes, dialogue, or state evaluations from this spec should emit structured JSON or Markdown containing `current_state`, `active_character_modifiers`, `dialogue_or_action`, and `next_state` matching the Plot Beats & State Machine above.
