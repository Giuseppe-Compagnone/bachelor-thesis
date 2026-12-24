# Engine scalability experiment

This is the workload reported in Chapter 5, Section 5.6. The original measurements are in [results.txt](results.txt). The first line of [revision.txt](revision.txt) identifies the simulator revision. The second records the Go version and platform.

## Reproduce the workload

Use Git, Python 3.9 or later and Go 1.26.5. From the root of this thesis repository, run the following commands. Skip the clone if you already have the full simulator history.

```sh
git clone https://github.com/Giuseppe-Compagnone/LWN-Simulator.git ../LWN-Simulator
python3 experiments/scalability/run.py ../LWN-Simulator
```

The script extracts the engine and contracts from the recorded revision into a temporary directory, generates the Go types and runs the test through a Go overlay. Go may need network access to download dependencies. The script prints fresh measurements to the terminal and leaves both checkouts and the recorded results unchanged.

## Interpret the results

Each configuration runs five times with a fresh engine, one virtual gateway, Class A ABP devices, EU868, ADR disabled and seed 42. Each device sends a four-byte unconfirmed uplink every ten simulated seconds. The test advances a manual clock and measures host elapsed time until the engine processes the event at 60 simulated seconds.

The expected uplink counters are 600, 6,000 and 12,000. They include lost and in-progress transmissions. The original host ran Linux amd64 on an AMD Ryzen 7 7735HS. Timings depend on the machine and current load. Initialization, shutdown, storage, interface updates and external transport are outside the measured interval.
