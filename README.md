# FleetOps

FleetOps lets you run a virtual warehouse from your browser. Watch robots pick up and deliver packages, make room for each other in shared aisles, and head to a charger when their batteries run low. If a robot breaks down, a maintenance robot can try to repair it. Some faults need outside help.

[Try the demo](#live-demo) · [Run it on your computer](#getting-started)

## Live demo

[Open the public demo](https://fleetops-ai.freeddns.org) and press **Play** in **Warehouse**. Ten robots move packages, and the robot marked **M** handles maintenance. Open **Operations AI** and look for **Maintenance & incidents** to follow breakdowns and repair attempts.

The public demo runs on built-in rules. You get your own 20-minute session, and the site can host up to eight visitors at once. If all spots are taken, the site gives you a link to try again.

![FleetOps warehouse map showing delivery robots, charging stations, and a maintenance robot](docs/warehouse-demo.jpg)

## How it works

1. **A package needs to move.** FleetOps picks a delivery robot with enough battery and plans a route to pick up and drop off the package.
2. **A robot breaks down.** FleetOps can send the maintenance robot if it can safely reach the repair spot. You can follow the attempt in the dashboard.
3. **A problem may need a decision.** With the optional AI assistant enabled, it can look at what happened and suggest a next step. For example, it can recommend giving an uncollected package to another robot.
4. **A person decides.** You can approve or reject the suggested fix. If you approve a handoff, FleetOps checks again that the other robot can still do the job. You can then watch whether the package is picked up and delivered.

The simulator handles everyday jobs and charging. The optional AI assistant helps investigate problems, and a person controls whether its suggestions are carried out.

## What the tests showed

- **A job recovered in the simulator.** In one test, a replacement robot delivered a package three simulation steps after taking over. In the matching run without a handoff, the package was still waiting after 200 steps.
- **11 of 12 AI suggestions passed review.** Each scenario ran once with a hint about which action to consider. The test scored the suggestions without carrying them out.
- **All 16 deliberately invalid answers were rejected.** These included answers that falsely claimed a person had approved a fix or a package had been delivered.
- **A test with prepared responses checked the path to approval.** All 56 recorded requests for warehouse information succeeded. Six of seven submitted suggestions were ready for approval. One used information that had since changed and was rejected.

These are small tests in a virtual warehouse. [AI and simulator test results](docs/phase5-evaluation-report.md) · [Saved AI responses](docs/evidence/p5-04-live-full.json) · [Tests with prepared responses](docs/evidence/agent07/offline-comparison.md)

## Getting started

For a guided local demo, use PowerShell 7, Node.js 24.21.0, Go 1.27.1, and Docker with a Linux engine that can run PostgreSQL 18.6. The guide walks you through reviewing a suggested handoff in your browser. [Start the guided demo](docs/phase4-demo.md#start) · [Shut it down](docs/phase4-demo.md#verify-and-shut-down)

To run the larger warehouse on its own, use Go 1.27.1 and start from the repository root.

```powershell
Set-Location backend
go run ./cmd/simrun -layout warehouse-v2 -seed 42 -ticks 200
```

The command prints the warehouse state after 200 steps as JSON, a text format you can save or inspect.

## For developers

| Project area | What it does |
| --- | --- |
| [Simulator and server](backend/) | Go runs the warehouse, validates recovery proposals, and exposes fleet data through GraphQL. PostgreSQL stores proposals, decisions, and results. |
| [AI assistant](agent/) | TypeScript and Mastra investigate incidents and prepare suggestions. The optional OpenAI connection is disabled on the public demo. |
| [Browser dashboard](web/) | React displays the warehouse, jobs, charging, maintenance, and recovery suggestions. The server streams live updates to the dashboard. |
| [Evaluation guide](evals/README.md) | Run tests with prepared responses or replay saved model responses. |
| [Hosting configuration](deploy/) | Docker and Caddy configuration for running the visitor site. |

An archived session keeps its decision records. Starting a new session creates a fresh warehouse. Planned work explores using AI to help prioritize and assign routine jobs. [Safety rules](docs/safety-rules.md) · [Visitor setup and limits](docs/pub-02.md#configuration-and-deployment-preparation) · [Deployment guide](docs/pub-03.md) · [Optional AI setup](docs/operations-manager.md)
