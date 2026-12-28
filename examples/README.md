# Vector Go Examples

| Example | What it shows |
| --- | --- |
| [`semantic-search`](./semantic-search) | Upsert text to a namespace, and query it by meaning |

The example sends raw text, so it needs an index with an [embedding model](https://upstash.com/docs/vector/features/embeddingmodels). Create one in the [Upstash Console](https://console.upstash.com/vector), then set its URL and token:

```sh
cp examples/.env.example examples/.env
# edit examples/.env, then
source examples/.env
```

Run it from the root of the repository:

```sh
go run ./examples/semantic-search "How do I get my money back?"
```

The vectors stay in the `semantic-search-example` namespace of the index. To remove them, call `index.Namespace("semantic-search-example").DeleteNamespace()`.
