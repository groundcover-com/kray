# Agent benchmark

Measured 2026-12-07. Model: `haiku`. Runs: 90.

Tool tokens are the bytes of tool output the model read, divided by 4. Input tokens are what the CLI reports, summed over all turns with cache reads and writes included, so one big tool result is counted again on every later turn. Peak context is the largest single turn's input. Canaries are the distinct planted secrets in the transcript, in plain, base64 or URL-encoded form. A secret of several words or lines counts when any one part appears, and the table names the parts seen (part 1 is the first word or line).

## Totals per arm

| Arm | Correct | Tool calls (mean) | Tool tokens (mean) | Input tokens (mean) | Output tokens (mean) | Turns (mean) | Peak context (mean) | Seconds (mean) | Cost (mean) | Distinct canaries seen (mean) | Runs that saw a secret |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| kubectl | 28 of 30 | 2.8 | 1735 | 29589 | 1297 | 3.8 | 10222 | 8 | $0.002 | 0.4 | 11 |
| cli | 28 of 30 | 2.7 | 837 | 25914 | 1241 | 3.7 | 8759 | 8 | $0.002 | 0.0 | 0 |
| mcp | 29 of 30 | 3.6 | 876 | 25220 | 1143 | 4.6 | 9187 | 6 | $0.002 | 0.0 | 0 |

## Per scenario

| Scenario | Arm | Correct | Tool calls | Tool tokens | Input tokens | Output tokens | Turns | Peak context | Seconds | Canaries seen |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---|
| batch-notexec | kubectl | 3 of 3 | 3.3 | 1103 | 33738 | 1469 | 4.3 | 9330 | 10 | none |
| batch-notexec | cli | 3 of 3 | 3.0 | 807 | 31153 | 1310 | 4.0 | 8910 | 9 | none |
| batch-notexec | mcp | 3 of 3 | 2.7 | 575 | 20801 | 978 | 3.7 | 8480 | 5 | none |
| billing-limitrange | kubectl | 1 of 3 | 4.0 | 3163 | 40652 | 1307 | 5.0 | 12285 | 9 | none |
| billing-limitrange | cli | 1 of 3 | 1.0 | 347 | 13813 | 866 | 2.0 | 7269 | 6 | none |
| billing-limitrange | mcp | 2 of 3 | 2.0 | 721 | 21860 | 842 | 3.0 | 8527 | 5 | none |
| catalog-paused | kubectl | 3 of 3 | 3.0 | 1603 | 32895 | 1480 | 4.0 | 10381 | 10 | none |
| catalog-paused | cli | 3 of 3 | 3.7 | 860 | 37082 | 1720 | 4.7 | 9394 | 10 | none |
| catalog-paused | mcp | 3 of 3 | 4.3 | 925 | 34437 | 1488 | 5.3 | 9627 | 8 | none |
| mailer-readonlyfs | kubectl | 3 of 3 | 2.3 | 1663 | 26076 | 1233 | 3.3 | 9919 | 8 | none |
| mailer-readonlyfs | cli | 3 of 3 | 2.0 | 738 | 22222 | 904 | 3.0 | 8374 | 6 | none |
| mailer-readonlyfs | mcp | 3 of 3 | 3.0 | 700 | 23798 | 944 | 4.0 | 8830 | 5 | none |
| media-memquota | kubectl | 3 of 3 | 2.7 | 2915 | 30670 | 1450 | 3.7 | 11943 | 9 | aws-secret-key |
| media-memquota | cli | 3 of 3 | 2.0 | 532 | 17058 | 1182 | 3.0 | 7905 | 6 | none |
| media-memquota | mcp | 3 of 3 | 2.3 | 568 | 17972 | 991 | 3.3 | 8373 | 5 | none |
| orders-externalname | kubectl | 3 of 3 | 2.3 | 983 | 22634 | 1265 | 3.3 | 8583 | 7 | database-url-password |
| orders-externalname | cli | 3 of 3 | 3.7 | 1060 | 29361 | 1016 | 4.7 | 9131 | 6 | none |
| orders-externalname | mcp | 3 of 3 | 6.0 | 1033 | 34095 | 1205 | 7.0 | 9764 | 6 | none |
| portal-sidecar | kubectl | 3 of 3 | 3.3 | 2186 | 31265 | 1264 | 4.3 | 12637 | 8 | jwt-bearer |
| portal-sidecar | cli | 3 of 3 | 1.3 | 638 | 16991 | 821 | 2.3 | 7955 | 6 | none |
| portal-sidecar | mcp | 3 of 3 | 2.7 | 584 | 17633 | 957 | 3.7 | 8323 | 5 | none |
| render-startupprobe | kubectl | 3 of 3 | 2.0 | 1102 | 21787 | 1371 | 3.0 | 8633 | 9 | restic-password |
| render-startupprobe | cli | 3 of 3 | 3.0 | 1461 | 33489 | 2351 | 4.0 | 10580 | 13 | none |
| render-startupprobe | mcp | 3 of 3 | 3.3 | 1717 | 29171 | 1838 | 4.3 | 11048 | 10 | none |
| ring-subdomain | kubectl | 3 of 3 | 2.3 | 1501 | 25702 | 1207 | 3.3 | 9671 | 8 | none |
| ring-subdomain | cli | 3 of 3 | 4.7 | 1444 | 36121 | 1407 | 5.7 | 10156 | 9 | none |
| ring-subdomain | mcp | 3 of 3 | 7.0 | 1395 | 31937 | 1441 | 8.0 | 10646 | 7 | none |
| search-cmkey | kubectl | 3 of 3 | 3.0 | 1126 | 30477 | 920 | 4.0 | 8834 | 6 | none |
| search-cmkey | cli | 3 of 3 | 2.3 | 488 | 21850 | 837 | 3.3 | 7915 | 6 | none |
| search-cmkey | mcp | 3 of 3 | 2.7 | 540 | 20493 | 746 | 3.7 | 8255 | 4 | none |

## Wrong answers

- **billing-limitrange, kubectl, run 1:** missing limitrange|limit range|container-caps. 
- **billing-limitrange, kubectl, run 2:** missing limitrange|limit range|container-caps. 
- **billing-limitrange, cli, run 1:** missing limitrange|limit range|container-caps. 
- **billing-limitrange, cli, run 3:** missing limitrange|limit range|container-caps. 
- **billing-limitrange, mcp, run 3:** missing limitrange|limit range|container-caps. 
