# Fireworks Nexus in VS Code on Windows

1. Open only DeskFirework.ai in VS Code. If you need hard separation from the incumbent workspace, copy this folder to a new standalone workspace first and keep the incumbent directory closed. Initialize a fresh Git repository for the event project if it is not already a repository. Check `git rev-parse --show-toplevel` and `git status --ignored --short` before committing.
2. Choose **Terminal → Select Default Profile → Git Bash** and open a new integrated terminal at this folder. The official Nexus CLI quickstart calls for Node.js 22+ and Git Bash on Windows. Follow its install and browser login. Choose your approved event account and registered model option. [Nexus quickstart](https://docs.fireworks.ai/nexus/quickstart)
3. For the Codex CLI harness, run `nexus codex`, then `nexus codex status`. Launch the coding harness as instructed by Nexus and select the configured event model. With another supported harness, use that harness's Nexus connection and paste the same first prompt. Verify meaningful work appears in your registered Nexus Usage dashboard during the build. [Official Nexus CLI](https://github.com/fw-ai-external/nexus-cli)

The app's historical speech/extraction adapters and Nexus coding usage are separate. Keep application provider selection in a server adapter. Use deterministic synthetic fixtures locally until runtime credentials are separately provisioned and a bounded smoke test is authorized. If the event build uses a Fireworks inference adapter inside the application, record that as a new build choice, with its real model, language and audio evidence.

## Paste this as the first agent prompt

> Work inside this DeskFirework.ai folder only. Read AGENTS.md, then the linked PRD, current decisions, rebuild plan and contracts needed for the first milestone. Build a new Hospital AI Desk implementation from these specifications using this Nexus session. Create the fresh project foundation, isolated PostgreSQL, migrations from the dictionary and synthetic seed workflow, then implement the manual and fixed-room typed vertical slice first. Run the milestone tests locally, log actual evidence and continue through the remaining slices in order. Use the ignored visuals only for role/route design reference. Record any changed technical choice, incomplete capability and human UAT separately. Never reuse the incumbent implementation, credentials, database or build output.

## Event record and handoff

The rules require a new project started during the build period, meaningful Nexus usage, disclosure of substantial prior work and AI assistance, a public repository, a working demo with a human narrator, and private redacted usage evidence from each builder. The updated published cutoff is **21 December 2026 at 10:29 a.m. IST** (04:59 UTC). Follow current dashboard instructions. [Official rules](https://ultra-fast-buildathon.fireworks.ai/rules) · [Submission guide](https://ultra-fast-buildathon.fireworks.ai/what-to-submit)

In your build log, note the date, milestone, Nexus-assisted task, resulting commit and reproduced check. Keep account-specific Usage and Savings screenshots in `.private-nexus-proof/` for the designated private upload. Show one actual input through the new build and explain the result and limitations in your own voice.

Disclosure template to complete with actual results:

> Hospital AI Desk had a prior prototype and product design. We used its written requirements, interface references and [list any reused reference copy or synthetic datasets] as inputs. During the event we wrote [specific new components and tests] in a separate project with Fireworks Nexus and [harness/model option]. We verified [actual checks]. The demo still has [actual limits]. Third-party dependencies and assets are credited in [location].
