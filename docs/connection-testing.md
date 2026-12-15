# Connection testing

`profiles test ID` validates the core configuration and does not open the local ports. `profiles test ID --probe https://probe.example/` opens both listeners, measures the dual HTTPS check, stores the latency and status on the profile, and stops the temporary worker.

Stored statuses use the words `Available`, `Unreachable`, and `Timeout`. ICMP, a separate DNS probe, and a bulk download test are not separate commands. A failed ICMP ping is not inferred. The HTTPS probe result is the measurement this client stores.

```sh
tunvexa profiles test "$id" --probe "$probe"
tunvexa profiles batch --group Office --probe "$probe"
tunvexa profiles list --sort latency
```

Batch testing uses the existing bounded worker and does not switch the active profile. Group tests that would change system routes are not run in parallel. The last test time is the profile `tested_at` field.
