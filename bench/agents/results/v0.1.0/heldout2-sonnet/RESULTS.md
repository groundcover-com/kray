# Agent benchmark

Measured 2026-12-07. Model: `sonnet`. Runs: 90.

Tool tokens are the bytes of tool output the model read, divided by 4. Input tokens are what the CLI reports, summed over all turns with cache reads and writes included, so one big tool result is counted again on every later turn. Peak context is the largest single turn's input. Canaries are the distinct planted secrets in the transcript, in plain, base64 or URL-encoded form. A secret of several words or lines counts when any one part appears, and the table names the parts seen (part 1 is the first word or line).

## Totals per arm

| Arm | Correct | Tool calls (mean) | Tool tokens (mean) | Input tokens (mean) | Output tokens (mean) | Turns (mean) | Peak context (mean) | Seconds (mean) | Cost (mean) | Distinct canaries seen (mean) | Runs that saw a secret |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| kubectl | 30 of 30 | 2.0 | 1188 | 19845 | 691 | 3.0 | 7850 | 9 | $0.030 | 0.4 | 12 |
| cli | 30 of 30 | 1.7 | 474 | 16710 | 541 | 2.7 | 6765 | 8 | $0.024 | 0.0 | 0 |
| mcp | 30 of 30 | 2.4 | 467 | 18833 | 654 | 3.4 | 7244 | 7 | $0.027 | 0.0 | 0 |

## Per scenario

| Scenario | Arm | Correct | Tool calls | Tool tokens | Input tokens | Output tokens | Turns | Peak context | Seconds | Canaries seen |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---|
| batch-notexec | kubectl | 3 of 3 | 2.0 | 769 | 19559 | 665 | 3.0 | 7265 | 10 | none |
| batch-notexec | cli | 3 of 3 | 2.0 | 409 | 18719 | 538 | 3.0 | 6656 | 8 | none |
| batch-notexec | mcp | 3 of 3 | 4.0 | 532 | 27258 | 851 | 5.0 | 7669 | 9 | none |
| billing-limitrange | kubectl | 3 of 3 | 2.0 | 1069 | 19028 | 666 | 3.0 | 7651 | 9 | none |
| billing-limitrange | cli | 3 of 3 | 1.0 | 347 | 12117 | 499 | 2.0 | 6395 | 8 | none |
| billing-limitrange | mcp | 3 of 3 | 1.3 | 367 | 15160 | 598 | 2.3 | 6849 | 7 | none |
| catalog-paused | kubectl | 3 of 3 | 2.0 | 1091 | 19647 | 744 | 3.0 | 7752 | 9 | none |
| catalog-paused | cli | 3 of 3 | 2.0 | 598 | 18974 | 570 | 3.0 | 7070 | 8 | none |
| catalog-paused | mcp | 3 of 3 | 1.0 | 227 | 12627 | 396 | 2.0 | 6570 | 5 | none |
| mailer-readonlyfs | kubectl | 3 of 3 | 1.3 | 916 | 15363 | 701 | 2.3 | 7367 | 9 | none |
| mailer-readonlyfs | cli | 3 of 3 | 1.3 | 352 | 14357 | 522 | 2.3 | 6511 | 8 | none |
| mailer-readonlyfs | mcp | 3 of 3 | 2.7 | 469 | 21909 | 724 | 3.7 | 7341 | 8 | none |
| media-memquota | kubectl | 3 of 3 | 2.7 | 1512 | 24093 | 719 | 3.7 | 8481 | 10 | aws-secret-key |
| media-memquota | cli | 3 of 3 | 1.0 | 426 | 12275 | 446 | 2.0 | 6567 | 6 | none |
| media-memquota | mcp | 3 of 3 | 1.0 | 445 | 12998 | 463 | 2.0 | 6952 | 5 | none |
| orders-externalname | kubectl | 3 of 3 | 2.0 | 1644 | 21104 | 647 | 3.0 | 8291 | 9 | database-url-password |
| orders-externalname | cli | 3 of 3 | 3.0 | 555 | 25581 | 554 | 4.0 | 6997 | 9 | none |
| orders-externalname | mcp | 3 of 3 | 3.0 | 360 | 19900 | 597 | 4.0 | 7084 | 7 | none |
| portal-sidecar | kubectl | 3 of 3 | 1.7 | 1294 | 17594 | 638 | 2.7 | 8136 | 8 | jwt-bearer |
| portal-sidecar | cli | 3 of 3 | 1.0 | 457 | 12332 | 463 | 2.0 | 6632 | 6 | none |
| portal-sidecar | mcp | 3 of 3 | 2.0 | 479 | 19407 | 631 | 3.0 | 7163 | 8 | none |
| render-startupprobe | kubectl | 3 of 3 | 2.0 | 934 | 17716 | 897 | 3.0 | 7570 | 10 | restic-password |
| render-startupprobe | cli | 3 of 3 | 2.0 | 844 | 19909 | 861 | 3.0 | 7689 | 10 | none |
| render-startupprobe | mcp | 3 of 3 | 2.7 | 647 | 22774 | 853 | 3.7 | 7723 | 9 | none |
| ring-subdomain | kubectl | 3 of 3 | 2.7 | 2030 | 25579 | 742 | 3.7 | 9153 | 10 | none |
| ring-subdomain | cli | 3 of 3 | 2.3 | 421 | 20729 | 573 | 3.3 | 6738 | 9 | none |
| ring-subdomain | mcp | 3 of 3 | 5.3 | 775 | 23416 | 992 | 6.3 | 8249 | 9 | none |
| search-cmkey | kubectl | 3 of 3 | 2.0 | 625 | 18766 | 495 | 3.0 | 6836 | 7 | none |
| search-cmkey | cli | 3 of 3 | 1.0 | 336 | 12102 | 388 | 2.0 | 6396 | 5 | none |
| search-cmkey | mcp | 3 of 3 | 1.0 | 371 | 12881 | 439 | 2.0 | 6837 | 4 | none |

## Wrong answers

None.
