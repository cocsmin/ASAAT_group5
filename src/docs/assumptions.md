
Everything the simulation assumes because the report, the Papyrus models or the
course material give no value. Nothing here is a fact about a real plant. Use this
list in the report ("the following assumptions were made") and to decide what to
change. Where a value lives in the code is given so it can be changed.

How to read the last column:

- **Keep**: simple, harmless, say it in the report.
- **Confirm**: the group should say yes or give a better value.
- **Real value needed**: only someone who knows the plant (or the customer) can fix it.
- **Change only if needed**: a better value costs effort and nothing in the exercises
  depends on it.

The recommendation is the simplest option that is still honest. Do not add
configuration or features for an assumption that nobody questions.

Related: [team-review.md](team-review.md) lists the decisions and bugs behind these
assumptions; time values that several systems share are in
`internal/timing/timing.go` and are checked by `internal/timing/timing_test.go`.

## 1. The product and the line

| # | Assumption | Value | Where | Recommendation |
|---|---|---|---|---|
| A1 | One product only: "Vanilla sponge" | one recipe, seeded in SQL | `internal/store/sql_mem.go`, `sql_mssql.go` | Keep. The report describes one line, not a catalogue |
| A2 | Pans per batch | 24 (was 6, then 30) | recipe seed `PansPerBatch` | Keep. Chosen from the cycle times, see section 6: the batter of the next batch takes about 20 s (17 s plus the 3 s withdrawal, T8), depositing a batch takes 24 s, so depositing never waits and a failed batch loses little |
| A3 | Pans in the pan loop, and the reserve in the hopper | 48 in the loop, plus a reserve of 100 % of them (48) in the pan hopper: 96 pans | `PAN_COUNT` and `PAN_RESERVE_PERCENT` in `docker-compose.yml` | Confirmed 18 Nov. About 17 pans are on the line at a time and a full cooling buffer holds 24 more (41), so with the washing station running at least 48 clean pans stay in the hopper. A damaged pan (UC12) is replaced by a new one 30 s later, so the number of pans does not shrink |
| A4 | Fill target and tolerance of the batter in a pan | 450 g +/- 5 g (1.1 %) | recipe seed | Keep. Chosen, see section 5: well inside the legal tolerance of the packaged product |
| A5 | Dose tolerance of every ingredient | 1 % (was 2 %); the load cell scatters 0.25 % | recipe seed, `internal/bat/dose.go` | Keep. Chosen, see section 5: industrial batching is accurate to about 0.3 to 1 % |
| A6 | Ingredients and stock | recipe grams per pan as before (flour 4000 g for 24 pans); 36000 g of each ingredient at the start; restock after 15 s with 2 x the recipe + 20000 g | seed, `internal/plm/plm.go` | Keep. Stock for about nine batches |
| A7 | Mixing time | 6 s | recipe seed | Change only if needed |
| A8 | A new order every 22 s, at most 2 not yet picked up | derived from the stage times | `internal/plm/plm.go` | Keep. It sets the pace of the whole line |
| A9 | Pallet | 24 cakes | `PALLET_SIZE` | Keep (equals the pans per batch, so one batch fills one pallet) |
| A10 | Trucks | three, assigned round-robin | `internal/plm/plm.go` | Keep. Nothing in the exercises depends on it |
| A11 | Cake core temperature at the tunnel exit | 97 C +/- 0.5 C | `internal/thm/thm.go` (UC9 business rule) | Keep, it comes from the use case |
| A12 | Core temperature up to which a cooled cake is accepted for packaging | 28 C (was 30); cooling brings a cake to 24 C with a scatter of 1 C | `model.TSafe`, `CoolMean`, `CoolSigma`, used by cooling and depanning | Keep. Chosen, see section 5: ambient plus a few degrees; a normal cake is 4 scatters below the limit and is never refused |
| A13 | Cooling buffer capacity | 24 pans (one batch) | `internal/thm/common.go` | Keep |
| A14 | Holding area before packaging | 6 cakes | `internal/fin/fin.go` | Change only if needed |
| A15 | Human inspection of the batter | simulated, 3 s, always "good" unless UC4 is injected | `internal/bat/bat.go` | Confirmed 24 Nov: stays simulated, no dashboard button |

## 2. Time

All production durations are *simulated* seconds (with `SIM_SPEED=1` they equal real
seconds). The supervision timers (heartbeat, keep-alive, timeouts) are real
(wall-clock) time. The split is deliberate.

| # | Assumption | Value | Recommendation |
|---|---|---|---|
| T1 | The simulation runs in seconds, not in plant time; Table II of the report gives no belt speed, baking time or throughput | seconds | Keep, and say so in the report. Real baking and belt figures depend on the oven, the pan and the batter, so none is invented (section 5) |
| T2 | UC10's 30 minutes (cooling failure to repair; buffer wait limit) are compressed | 40 s, a fixed factor of 45 | Keep |
| T3 | Step times | depositing 1 s per pan; three baking zones 2 s each; exit check 0.5 s; cooling 4 s; depanning, inspection, wrapping, cartoning 1 s each; washing 0.6 s + drying 0.4 s (a continuous washer, 1 pan per second like every other FIN step); dosing 1.2 s per ingredient | Change only if needed. They are chosen so that the picture is watchable |
| T4 | Heartbeat T_hb | 5 s for every system, PLM included | Keep. Decided by the group |
| T5 | Detection of a stopped controller | 15 s (3 x T_hb, THM-REQ-72); the MQTT keep-alive (5 s, dead after 7.5 s) is an extra and faster | Keep |
| T6 | A container that does not restart by itself | escalated to Maintenance after 45 s (THM-REQ-73 allows 60 s) | Keep |
| T7 | Batter that waits too long for depositing to work again is discarded | 25 s (BAT parameter P3, called T_batter in the BAT model since 13 Nov); BAT-INSP checks once a second, so 26 s; counted from approval, before and after the handoff (THM-DEP discards a queued batter too, since 24 Nov; `team-review.md`, section 3, item 11) | Confirmed 24 Nov (25 s, the implementation's choice: longer than the 1.5 x keep-alive of 7.5 s that a restarted station needs to be noticed, shorter than the 120 s of dosing) |
| T8 | Retries | ingredient request repeated after 20 s; the ingredients are collected 3 s after the reservation; a held order is restocked after 15 s; order sent again after 40 s; every database call times out after 3 s; event outbox retried every second; state saved every 3 s | Keep. The test in `internal/timing` checks that they fit together |
| T9 | Faults the system repairs by itself, injected for the demo | depositing jam 30 s; no-pan wait 4 s; recalibration 6 s; wrong speed corrected after 10 s; band sections restart 1.5 s apart | Keep |

## 3. Architecture and operation

| # | Assumption | Value | Recommendation |
|---|---|---|---|
| S1 | One container per station (14 stations, plus BT and MON), plus broker, SQL Server, MongoDB; the dashboard is a separate demo container | decided by the group (3 Nov), see stations.md | Keep |
| S2 | The dashboard (`ui`) is for the experiments and the demo, not part of the real plant | MON has no user interface | Confirmed by the group (9 Nov) |
| S3 | MongoDB holds the traveling pan documents and the saved state of the nodes; the group treats it as experiment data | `mongo-down` scenario dropped | Keep |
| S4 | Without the monitor no new batch is started; the line finishes what it has | PLM releases no order and BAT-DOSE starts no batch; the batches already made go on through mixing, depositing, baking, cooling and finishing | Confirmed by the group (9 Nov): the line continues, only no new batches are created |
| S5 | The broker is anonymous, no TLS; SQL Server uses a development password | security is not a stated quality attribute | Keep, and name it in the report as out of scope |
| S6 | The dashboard buttons play Maintenance: anyone can confirm a repair; no login, no role | | Keep for the demo |
| S7 | The `ctl` container (demo profile) can control every container on the machine through the Docker socket; it also stands in for the platform supervisor that restarts a frozen container when MON asks | opt-in; in a plant the container platform restarts a hung container (for example a Kubernetes liveness probe) | Keep, opt-in only |
| S7a | The platform supervisor always answers, and restarts a frozen container within 30 s (`RDMAX` in `supervision.xml`) | not measured beyond the experiment (at most 15.33 s from the freeze); without it (stack started without the demo profile, or the supervisor down) a frozen container stays down and MON opens a Maintenance ticket after 45 s, as before 9 Dec | Name it in the report as a limit |
| S8 | Sparkplug B is used with deviations: nodes read each other's data messages directly; QoS 1 and persistent sessions for handoffs; state is repeated with the heartbeat instead of MQTT retained messages | see decisions.md section 1 | Confirmed 24 Nov (Elena delegated the choice to the implementation, with the reasons in decisions.md section 1) |
| S9 | Every handoff carries a message id and every event an event id, so receivers drop duplicates | not in any port description | Keep |
| S10 | Failure injection (`Fault injection`) and `Node Control` messages exist only for the demo | outside the 14 signals | Keep |

## 4. The experiment

| # | Assumption | Value | Recommendation |
|---|---|---|---|
| E1 | Availability counts the time the controller does not answer, not the time the line takes to produce again | about 1 s per crash; production recovery reported next to it | Keep |
| E2 | Failures are random, not scheduled: every failure case has a rate per hour of operation of its container (the `PerHour` column of the fault catalog); `FAULT_RATE` multiplies all rates | 3 an hour for a wrong fill weight, 0.1 an hour for a machine that breaks, 0.1 an hour for a container crash, and so on (about 32 failures an hour over the whole factory at rate 1, most of them handled by the system itself) | Confirmed 24 Nov (the values are the implementation's choice, Elena delegated it). The rates are chosen, not measured; the group may change any number in `internal/model/faults.go` |
| E3 | Which faults are measured | every container crashing alone, the baking tunnel frozen, several stations frozen together, and a long run in which the factory fails by itself | Keep |
| E4 | Runs | 15 per scenario for the single faults; one run of 2 hours with the random failures at twice the catalog rates (the same as 4 hours of the catalog); one machine, real speed (`SIM_SPEED=1`) | Keep |
| E5 | THM-REQ-76 and -78 (stop new pans and react to the band within 1 s) are not measured | | Keep unmeasured unless the course asks for it |

## 5. Where the realistic values come from

The values that needed a real number were chosen by the implementation after a look at
public sources. The sources are partial: they give orders of magnitude, not a standard
for this plant, so the figures stay assumptions.

- **Fill weight, 450 g +/- 5 g (A4).** The legal rule for prepackaged goods (EU directive
  76/211/EEC) lets a single package of a nominal 300 to 500 g be short by at most 3 %,
  which is 13.5 g for 450 g (table as reproduced by the [Austrian metrology
  authority](https://bev.gv.at/en/Topics/Metrology-Service/Legal-Metrology/Prepackages.html);
  the directive text is on [EUR-Lex](https://eur-lex.europa.eu/eli/dir/1976/211/oj) and
  has been amended, check the current Annex I before quoting). The rule applies to the
  packaged product, which weighs less than the batter after baking, so 5 g on the batter
  is a conservative internal limit, not the legal one.
- **Dose tolerance, 1 % (A5).** Vendor and trade material gives about 0.3 % for blending
  bakery ingredients and +/- 0.25 % to +/- 1 % for dosing belt scales, and about 1 % for a
  small liquid dose ([Baidu b2bwiki](https://b2bwiki.baidu.com/en/encyclopedic/weighing-and-batching-system),
  [Baking Business](https://bakingbusiness.com/articles/52058-scaling-transfers-critical-to-minor-micro-ingredient-accuracy),
  [Instrumentation.co.uk](https://www.instrumentation.co.uk/raising-accuracy-in-dosing-improves-product-quality-for-bakery/)).
  The old 2 % was looser than any of them; 1 % is the upper end of the range, and the
  simulated load cell scatters 0.25 %, so a normal weighing almost never fails and a
  failure case is always an injected one.
- **Cooling before packaging, 28 C (A12).** Sources agree that cakes must be cooled to a
  stable core temperature before slicing and packaging and that packing too warm makes the
  packaging warp and leak ([Buhler](https://www.buhlergroup.com/global/en/campaigns/NAM_Solutions_for_cake.html),
  [Making.com](https://making.com/equipment/sponge-cake-cooling-tunnel)), but I found no
  number. UC10 only says "room temperature". The value is chosen: a packing hall at 20 to 25 C
  plus a margin of a few degrees, 28 C. It has no source and the group may change it in one
  place (`model.TSafe`); the cooling mean (24 C) and scatter (1 C) are assumptions too.
- **Baking time, belt speed, throughput (T1).** The same sources say that temperature and
  belt speed are set together for each product, pan size and oven, so there is no single
  real figure. Typical sponge cakes bake for tens of minutes; that is general knowledge,
  not something the search confirmed. The simulation therefore stays in seconds (T1, T2)
  and its throughput is not a plant figure.
- **Core temperature at the tunnel exit, 97 C +/- 0.5 C (A11).** Comes from the use case,
  not from a source.

## 6. How the batch and pan numbers were chosen

Every station of the line works at one pan per second (depositing, depanning, quality check,
wrapping, cartoning, washing), so the line carries at most 3600 pans per hour and is balanced:
no station is faster than the others. Measured in the scenarios, the line ships about 1.1 pans
per second, which is that limit.

- **Pans per batch (24).** Preparing the next batch (dosing 5 x 1.2 s, mixing 6 s, inspection
  3 s, hand-over, and the 3 s in which PLM collects the ingredients) takes about 20 s. Depositing a batch of N pans takes N s. If N is below 20
  depositing waits for batter; above it batter prepared early waits (up to 25 s, P3). 24 keeps
  depositing busy with a margin of about 40 percent and no batter waiting too long. A batch
  of 30 gave the same throughput but lost more when a batch failed (a discarded batch is
  24 pans instead of 30) and needed more pans in the loop.
- **Pans in the loop (48).** At one pan per second a pan spends about 14 to 17 s on the line,
  so about 17 pans are on the line. During a cooling failure the buffer holds up to 24 more
  (FC15 to FC18). 17 + 24 = 41, so the loop has 48 pans. Since 18 Nov the pan hopper holds a reserve of as many again (`PAN_RESERVE_PERCENT = 100`): 96 pans, at least 48 of them clean in the hopper while the washing station runs. With the washing station down the hopper empties at one pan per second, the reserve is what keeps depositing going for about 48 s more (FC23).
- **Throughput cannot be raised by a larger batch.** Only a faster slowest station would raise
  it; all station times are assumptions (T3), so this is not an optimisation of a real plant.

## 7. Random failures and the maintenance crew

Real failures are random: nothing breaks on a timer. The factory therefore has a random mode:

- `FAULT_RATE` (default 0 = nothing fails by itself, which the scenarios need): every container
  makes each of its failure cases happen at random, as a Poisson process with the rate in the fault
  catalog (`PerHour`) times `FAULT_RATE`. A faster simulation (`SIM_SPEED`) lives through more
  hours per second, so the rates scale with it.
- `CREW_SECONDS` (default 0 = a person presses "Mark repaired"): the dashboard container plays
  the maintenance crew and repairs every open ticket after a random time of 0.5 to 1.5 times
  `CREW_SECONDS` of simulated time.
- The rates are orders of magnitude, not data from a plant: failures that the system handles itself
  (a wrong fill weight, an overcooked cake, a rejected batter) happen several times an hour;
  failures that need Maintenance (a machine breaks, the cooling stops) every ten hours of
  operation of that machine; a container crash every ten hours; a container that stops answering
  every fifty hours. At rate 1 that is about 32 failures an hour over the 16 containers, of which about
  1.4 need Maintenance.
- Start it with `FAULT_RATE=2 CREW_SECONDS=40 docker compose --profile demo up -d` and read the
  result with `go run ./cmd/scenario -duration 2h availability` (see [experiment.md](experiment.md)).
