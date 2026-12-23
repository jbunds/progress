[scc]:    https://github.com/boyter/scc
[cocomo]: https://en.wikipedia.org/wiki/COCOMO

#### code metrics via [`scc`][scc]

see also [COCOMO][cocomo] on Wikpedia

---

```
$ date
Wed Dec 23 01:21:07 CET 2026
```

```
$ scc --exclude-dir .git --include-ext go,yml,yaml --dryness --by-file --wide
─────────────────────────────────────────────────────────────────────────────────────────────────────────────
Language                    Files        Lines     Blanks   Comments         Code Complexity Complexity/Lines
─────────────────────────────────────────────────────────────────────────────────────────────────────────────
Go                             29        3,512        431        415        2,666        349            13.09
(ULOC)                                   2,008
─────────────────────────────────────────────────────────────────────────────────────────────────────────────
progress_test.go                           463         50          2          411         56            13.63
themes.go                                  383         40          7          336          1             0.30
render_test.go                             276         26          0          250         23             9.20
progress.go                                274         41         66          167         24            14.37
progress_bench_test.go                     231         26        103          102          9             8.82
integration_test.go                        214         20         70          124         23            18.55
render.go                                  194         36         33          125         25            20.00
term_test.go                               141         22          0          119         27            22.69
tracker_test.go                            122         10          0          112         20            17.86
format_test.go                             113         10          1          102         15            14.71
renderloop_test.go                         107         17         14           76          5             6.58
term.go                                     93         15         11           67         17            25.37
color.go                                    90         11         14           65         19            29.23
examples/fractional/main.go                 77         13          2           62         10            16.13
examples/smoke/main.go                      73         10         10           53          7            13.21
format.go                                   72          8          8           56         10            17.86
examples/weight-based/main.go               60         10          2           48          4             8.33
ansi.go                                     57          2         44           11          0             0.00
themes_test.go                              57          4          0           53          4             7.55
standard.go                                 54          8          1           45         19            42.22
color_test.go                               52          4          0           48          6            12.50
tracker.go                                  51         10          6           35          2             5.71
examples/flags.go                           51          4          4           43          4             9.30
layout.go                                   46          5          1           40          0             0.00
fraction.go                                 45          7          3           35          2             5.71
pool.go                                     41          7          7           27          2             7.41
unique.go                                   41          7          1           33         15            45.45
percent.go                                  22          4          5           13          0             0.00
init_test.go                                12          4          0            8          0             0.00
─────────────────────────────────────────────────────────────────────────────────────────────────────────────
YAML                            8          400         18          7          375          0             0.00
(ULOC)                                     271
─────────────────────────────────────────────────────────────────────────────────────────────────────────────
.golangci.yml                              128          1          4          123          0             0.00
.github/workflows/test-go.yml              121          4          0          117          0             0.00
.github/workflows/lint-go.yml               39          4          0           35          0             0.00
.pre-commit-config.yaml                     34          1          2           31          0             0.00
.github/workflows/arbitre.yml               27          4          0           23          0             0.00
.github/workflows/pages.yml                 26          3          0           23          0             0.00
.github/dependabot.yml                      20          1          1           18          0             0.00
.github/arbitre.yml                          5          0          0            5          0             0.00
─────────────────────────────────────────────────────────────────────────────────────────────────────────────
Total                          37        3,912        449        422        3,041        349            11.48
─────────────────────────────────────────────────────────────────────────────────────────────────────────────
Unique Lines of Code (ULOC)              2,278
DRYness %                                 0.58
─────────────────────────────────────────────────────────────────────────────────────────────────────────────
Estimated Cost to Develop (organic) $86,857
Estimated Schedule Effort (organic) 5.43 months
Estimated People Required (organic) 1.42
Processed 130,042 bytes, 0.130 megabytes (SI)
─────────────────────────────────────────────────────────────────────────────────────────────────────────────
```
