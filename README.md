<img src="images/mark.svg" alt="" width="72" height="72">

# quilzo.github.io

The manual of [Quilzo](https://github.com/Quilzo/Quilzo) is at **[quilzo.io/manual](https://quilzo.io/manual/)**.

This was the address of the guide to the Quilzo that ran on a server, which is no
longer offered. Every old address still answers, with a small page that leads to
the part of the new manual that fits.

## The old pages

They are in the history of this repository, as they were on 28 December 2026:
[a3be32a](https://github.com/Quilzo/quilzo.github.io/tree/a3be32aad396faef7afe8babb0396adc0c06a87a).
The text of each is in
[src/pages](https://github.com/Quilzo/quilzo.github.io/tree/a3be32aad396faef7afe8babb0396adc0c06a87a/src/pages),
and its pictures are in
[images](https://github.com/Quilzo/quilzo.github.io/tree/a3be32aad396faef7afe8babb0396adc0c06a87a/images).

## What is here

```
moved.txt     every old address, the new one, and its name
kept/         two addresses that stay: programs write them into data as names
gen/          makes the pages: Go, standard library only
```

```sh
go run ./gen           # make the pages
go run ./gen -check    # fail if a page is not what moved.txt makes
go run ./gen -live     # fail unless every new address is there on quilzo.io
```

The checks run the last two. A page here may only lead to one that is there:
quilzo.io once sent `/manual/` to this place, and if both led to each other,
people would go round in a circle. For the same reason the pages lead to
`/manual/?old`: a browser that remembers the old way does not know that address.

## Licence

Apache License 2.0; see [LICENSE](LICENSE).
