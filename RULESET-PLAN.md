# Mania, Catch, and Taiko implementation plan

## 1. Share the existing single-song workflow

- Keep existing launcher mode numbers stable when adding **Play osu!mania** and **Play osu!catch**. Filter the song picker by chart ruleset. Resolve maps, media, and replays from the configured stable folders or the single lazer library. Match replay revisions by MD5.
- Route Mania and Catch through Danser's existing live, replay, screenshot, and recording loops. Use one map-clock simulation per ruleset for live input and replay playback. Keep playback rate, input calibration, and render timestamps distinct.
- Put **Use skin hitsounds** under Audio and default it on for existing profiles. Apply it to gameplay samples in all modes. Keep beatmap samples, built-in fallbacks, and UI sounds independently available.

## 2. Establish native chart coverage

| Ruleset | Parsing and gameplay | Skinning |
| --- | --- | --- |
| Mania | Derive lanes from CircleSize and object X. Decode the replay column mask from the X field. Handle chords, tap windows, and hold heads, releases, and misses. Start with native charts and single-stage layouts before adding Standard converts and dual stages. | Parse repeated `[Mania]` sections by `Keys`. Apply column widths and spacing, hit line, colors, and key and note asset overrides. Verify hold textures and per-column fallbacks with a Mania skin. Track named stage art, upscroll flips, animation, and native HUD layout separately. |
| Catch | Convert circles to fruit, slider events to fruit and droplets, and spinners to banana showers. Interpolate recorded catcher X. Model movement, dash, catch width, and hyperdash. Validate each nested object type against lazer before claiming scoring parity. | Load fruit overlays, catcher states, trails, and `[CatchTheBeat]` hyperdash colors. Test a Catch skin and a skin with missing assets. Reuse common HUD elements where their data is available. |
| Taiko | Verify exact Great, OK, and Miss boundaries before changing judgement. Compare live input timestamps, track offsets, and clock rate with lazer. Exercise close note spacing and simultaneous big hits. | Preserve existing assets and sample providers. Apply shared gameplay audio settings and retain Classic and generated fallback banks. |

## 3. Add mods with ruleset-specific verification

- Start with fixed clock-rate mods (`DT`, `NC`, `HT`, `DC`) and difficulty mods (`EZ`, `HR`) only where the ruleset effect is implemented. Respect replay-embedded settings and preserve the custom rate from lazer. Validate mode-specific effects independently, including Taiko's OD caps and Mania's real-time hit windows.
- Add transforms and visual mods in groups. For Mania, prioritize Mirror and verify key-count mods only after the convert generator exists. For Catch, prioritize Mirror, Hard Rock positioning, Hidden, and Flashlight. For Taiko, prioritize Swap, Hidden, Flashlight, and Classic. Seeded transforms, dynamic rates, and fail or automation mods need their own fixtures.
- Expose the runtime-supported list in the launcher. Reject unsupported replay mods explicitly so the presentation does not silently claim a different ruleset or chart.

## 4. Review gates

- Compare exact boundary judgements, multi-key input, holds, catcher interpolation, hyperdash, and speed-adjusted timing against upstream fixtures.
- Launch native charts through a lazer-only profile and with a stable chart. Render real supported replays and verify the chart hash, skin assets, hit results, and audio. Check one older Standard configuration and the working Taiko replay path.
- Have the gameplay reviewer exercise normal entry points. Have the workflow reviewer check mode switching, map and replay selection, mod labels, and shared settings. Record any parity gaps in the delivery notes.

## References

- [Mania ruleset](https://github.com/ppy/osu/blob/master/osu.Game.Rulesets.Mania/ManiaRuleset.cs), [Mania timing windows](https://github.com/ppy/osu/blob/master/osu.Game.Rulesets.Mania/Scoring/ManiaHitWindows.cs), [Mania legacy skinning](https://osu.ppy.sh/wiki/en/Skinning/osu%21mania)
- [Catch beatmap converter](https://github.com/ppy/osu/blob/master/osu.Game.Rulesets.Catch/Beatmaps/CatchBeatmapConverter.cs), [Catch slider events](https://github.com/ppy/osu/blob/master/osu.Game.Rulesets.Catch/Objects/JuiceStream.cs), [Catch legacy skinning](https://osu.ppy.sh/wiki/en/Skinning/osu%21catch)
- [Taiko timing windows](https://github.com/ppy/osu/blob/master/osu.Game.Rulesets.Taiko/Scoring/TaikoHitWindows.cs), [lazer skin provider order](https://github.com/ppy/osu/wiki/Skinning-structure), [skin.ini reference](https://osu.ppy.sh/wiki/en/Skinning/skin.ini)

## First-pass scope

- The launcher and CLI support live native Mania and Catch, plus playback, screenshot and video rendering for supported replays. Mania is single-stage 1K–10K. Catch also accepts Standard converts when matched to a Catch replay.
- The launcher shows the supported fixed-rate and ruleset-specific mods. More advanced transforms, dynamic rates, fail conditions, conversions to Mania or Taiko, and the full lazer skin layout API for Mania and Catch are follow-up work.
- Legacy skin textures and per-key-count configuration are supported. Mania hold assets, Catch fruit and catcher artwork, and gameplay samples have fallbacks. Exact sprite animations, orientation options and all native HUD components still require individual coverage.
- Taiko Great/OK/Miss formulas already matched lazer. This pass corrects live playback calibration and interpolation between track position reports. Physical device latency needs a test on the player's input and audio hardware.

### Preview checks

- The launcher opened **Startear [7K Lv.18]** with Half Time and **Clifford’s Theme Song [Rain]** from the lazer library with stable paths disabled.
- Replay checks used **ĀkalaMania! (Circles)** and **asuasu_yura+skin ver1.7 - Catch Taiko**. The selected Startear and Clifford runs matched lazer’s judgement totals and combo. Other replay fixtures exposed a few remaining tier or fruit differences. An older stable Mania replay rendered with modern hold scoring, which changes its combo and score.
- Taiko’s tested Double Time replay matched lazer’s judgements, combo, and score. Separate runs exercised Hard Rock, Half Time, Nightcore, and Easy. Shared skin hitsounds switched Delta between its own samples and the Classic fallback without changing the judgement totals.
- A Mania audio fixture verified explicit additions, an indexed beatmap sound, and an explicitly named sound. Key-order, hold breaks, Catch dash, and Taiko clock correction have targeted tests.
- The next visual pass compared **Blastix Riotz [ADVANCED]** with ĀkalaMania and **Clifford’s Theme Song [Platter]** with Motionctb against 1280 × 720 osu!stable screenshots of the same charts and skins. Mania now uses the legacy receptor and note anchors, and Catch uses the reference playfield and catcher scale. Catch trails and caught-fruit stacks and some Mania HUD art still differ.
- The Windows bridge uses installed lazer difficulty and performance calculators. An independent native replay decode matched Danser’s stars and replay PP for Blastix Riotz (Classic), Clifford [Platter] (Nightcore), and Black and White [Oni] (Double Time).
