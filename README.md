# LWN Simulator v2

**Design and development of a platform for simulating LoRa and LoRaWAN networks**

The Italian edition is the official thesis submitted to the University of Catania. The English translation is provided for international readers. For citations or questions of interpretation, please refer to the Italian original.

| Edition | Read on GitHub | Download |
| --- | --- | --- |
| Italiano · Official thesis | [Tesi di laurea · 79 pages](thesis/Thesis-IT.pdf) | [PDF](https://raw.githubusercontent.com/Giuseppe-Compagnone/bachelor-thesis/main/thesis/Thesis-IT.pdf) |
| English · Unofficial translation | [English translation · 67 pages](thesis/Thesis-EN.pdf) | [PDF](https://raw.githubusercontent.com/Giuseppe-Compagnone/bachelor-thesis/main/thesis/Thesis-EN.pdf) |

**Giuseppe Compagnone** · Bachelor's degree in Computer Science, academic year 2025/2026  
Department of Mathematics and Computer Science, University of Catania  
Supervised by Prof. Federico Fausto Santoro

[Simulator source code](https://github.com/Giuseppe-Compagnone/LWN-Simulator) · [User documentation](https://giuseppe-compagnone.github.io/LWN-Simulator/docs/) · [Experiment files](experiments/scalability/) · [Citation](CITATION.cff)

## Abstract

A sensor can be within range of a gateway and still fail to deliver a measurement. Radio conditions, receive windows and the state of a LoRaWAN session all affect the outcome. This thesis explores how a simulator can make those interactions observable, from the first transmission to the application payload.

LWN Simulator v2 builds on [UniCT-ARSLab's LWN-Simulator](https://github.com/UniCT-ARSLab/LWN-Simulator). A discrete-event engine models channel occupancy, collisions, RAW LoRa traffic and LoRaWAN sessions. The web and desktop interfaces let users reuse network configurations, follow a run and inspect the history of individual devices and gateways. Virtual gateways can also exchange messages with an external network server.

## Inside the thesis

| Chapter | Focus | English source |
| --- | --- | --- |
| 1 | Radio modulation, LoRaWAN frames, activation and receive windows | [Fundamentals](english/chapter1.tex) |
| 2 | Original simulator, design requirements and scope of the contribution | [Objectives](english/chapter2.tex) |
| 3 | Web and desktop clients, shared state and persistent profiles | [Platform design](english/chapter3.tex) |
| 4 | Scheduling, radio propagation, frame classification and external gateways | [Simulation engine](english/chapter4.tex) |
| 5 | Functional tests, ChirpStack interoperability and performance | [Evaluation](english/chapter5.tex) |

![Figure 3.1. The browser and Electron load a common frontend. Its SDK connects to the Go backend over HTTP and WebSocket. The backend manages storage and invokes the engine, which exchanges Semtech UDP packets with external services.](assets/architecture.png)

## Experimental results

In the local ChirpStack testbed, two Class A devices initially received no application downlink. The server was waiting for responses to MAC commands. After the engine began returning the required responses, delivery increased from **four of six to six of six**. A separate test recorded all six expected acknowledgments. These tests used virtual gateways and evaluated software interoperability.

The scalability experiment measured host time to process **60 simulated seconds** with a manual clock, one virtual gateway and periodic unconfirmed uplinks. Each row summarizes five runs.

| Devices | Uplinks counted | Median | Range |
| ---: | ---: | ---: | ---: |
| 100 | 600 | 22 ms | 19–22 ms |
| 1,000 | 6,000 | 194 ms | 184–213 ms |
| 2,000 | 12,000 | 364 ms | 349–370 ms |

The measurements cover the engine alone. They exclude storage, interface updates and external transport. See the [reproduction guide](experiments/scalability/README.md) and [original measurements](experiments/scalability/results.txt).

## Build from source

Use a recent TeX Live distribution with pdfLaTeX, BibTeX, latexmk, TikZ, CM-Super and Italian and English language support. Run Make from the repository root.

| Command | Output |
| --- | --- |
| `make pdf` | `build/main.pdf` from [main.tex](main.tex) and [parts/](parts/) |
| `make english` | `build/english.pdf` from [english.tex](english.tex) and [english/](english/) |
| `make all` | Both editions |
| `make clean` | Removes generated build files |

Both editions use the same [bibliography](bibliography.bib), [academic metadata](config/metadata.tex) and [university logo](Images/). The [build workflow](.github/workflows/build.yml) checks references and uploads fresh PDFs as artifacts. The archived copies in [thesis/](thesis/) remain unchanged.

## Citation and reuse

Giuseppe Compagnone (2026). *LWN Simulator v2: progettazione e sviluppo di una piattaforma per la simulazione di reti LoRa e LoRaWAN*. Bachelor's thesis, Università degli Studi di Catania.

See [CITATION.cff](CITATION.cff) for machine-readable citation metadata. The author's original text and figures are available under CC BY 4.0 and the experiment code under MIT. The university logo and third-party material are excluded. See [LICENSE](LICENSE).
