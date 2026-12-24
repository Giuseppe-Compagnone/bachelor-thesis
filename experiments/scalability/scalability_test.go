package runtime

import (
    "fmt"
    "testing"
    "time"

    contracts "github.com/Giuseppe-Compagnone/lwn-contracts/generated"
    "github.com/Giuseppe-Compagnone/lwn-engine/types"
)

func TestThesisScalability(t *testing.T) {
    const horizon = 60 * time.Second
    for _, count := range []int{100, 1000, 2000} {
        devices := make([]contracts.Device, count)
        for i := range devices {
            device := validDevice(fmt.Sprintf("00000000-0000-4000-8000-%012x", i+1))
            configureABP(&device)
            device.DevEUI = fmt.Sprintf("70B3D57E%08X", i+1)
            device.ABPConfig.DevAddr = fmt.Sprintf("%08X", 0x26010000+i+1)
            device.AdvancedConfig.ADREnabled = false
            devices[i] = device
        }
        gateway := validGateway("00000000-0000-4000-8000-aaaaaaaaaaaa")
        for rep := 1; rep <= 5; rep++ {
            clock := types.NewManualClock(0)
            done := make(chan time.Time, 1)
            runtime, err := New(contracts.SimulationConfig{Speed: 1, Seed: int64Ptr(42)}, devices, []contracts.Gateway{gateway}, types.Options{
                Clock: clock,
                EventSink: func(event contracts.SimulationEvent) {
                    if event.Message == "thesis measurement boundary" {
                        done <- time.Now()
                    }
                },
            })
            if err != nil { t.Fatal(err) }
            startEngine(t, runtime)
            if err := runtime.Schedule(types.ScheduledEvent{
                ID: "thesis-scale-boundary", At: horizon, Type: contracts.SchedulerEventScheduled,
                Message: "thesis measurement boundary",
            }); err != nil { t.Fatal(err) }

            started := time.Now()
            if err := clock.Advance(horizon); err != nil { t.Fatal(err) }
            select {
            case finished := <-done:
                _, metrics := runtime.StateAndMetrics()
                if metrics.TotalUplinks != int64(count*6) {
                    t.Fatalf("unexpected airtime workload: %d uplinks", metrics.TotalUplinks)
                }
                t.Logf("devices=%d run=%d elapsed_ms=%.3f uplinks=%d", count, rep, float64(finished.Sub(started))/float64(time.Millisecond), metrics.TotalUplinks)
            case <-time.After(20*time.Second):
                t.Fatal("simulation did not reach the measurement boundary")
            }
            stopEngine(t, runtime)
        }
    }
}
