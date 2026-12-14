# goblade-spaceless

Remove ASCII whitespace between adjacent markup boundaries in GoBlade templates or apply the same PHP replacement directly to a Go string.

The package ports [hedronium/spaceless-blade](https://github.com/Hedronium/SpacelessBlade).
It renders the body between `@spaceless` and `@endspaceless` before applying the replacement.
The fixture suite replays 124 PHP cases and pins both outputs wherever they differ.

| If you want to… | Read |
| --- | --- |
| Install the module and render a first block | [Getting started](getting-started.md) |
| Understand what the scan changes and how GoBlade accounts for it | [The spaceless directive](spaceless.md) |
| Enable it in an application | [Laravel for Go](laravel.md) |
| Compact a list, an included partial, or an HTML string | [Cookbook](cookbook.md) |
| Move a template from PHP Blade | [Migrating from PHP](migrating-from-php.md) |
| Diagnose syntax, whitespace or output limit errors | [Troubleshooting](troubleshooting.md) |

See the [parity matrix](../parity.toml) for individual fixture references and the
[security policy](../SECURITY.md) for private vulnerability reporting.

Community package, not affiliated with Laravel.
