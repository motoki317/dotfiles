# Examples

Each example shows the reader's question, the answer at the top, and how the structure under it answers what the answer raises. The published examples were popular posts written before LLM writing became common. They are not perfect; read them for their structure, not their style.

## A report in a thread (invented)

The owner asked for a fix to the update check failing at startup. Their question is 「直った？ 自分は何をすればいい？」.

Before, in the order the work was done:

> 調査したところ、まず更新チェックのログを確認し、GitHub APIが403を返していることが分かりました。原因はUser-Agentヘッダーがなかったことです。そこでHTTPクライアントを共通化し、ついでにタイムアウトも10秒に変更しました。テストを3件追加し、すべて通っています。なお、リトライ処理は今回は入れていません。PRは #123 です。レビューをお願いします。

After, from the answer down:

> 起動時の更新チェックの失敗は直りました。PR #123 のレビューをお願いします。
> • 原因: GitHub APIへのリクエストにUser-Agentがなく、403で拒否されていました。
> • 確認: 修正前に失敗するテストを足し、修正後に通ることを確かめました。実機でも起動時に最新版を検出します。
>
> 依頼になかった変更が1つあります。タイムアウトを30秒から10秒に縮めました。不要なら外します。

- The answer and the request come first.
- Both bullets answer the one question the answer raises: 「本当に直った？」.
- The timeout change is another kind of item, a decision for the owner, so it gets its own block.
- The retry sentence raised a question it did not answer, so it is gone.

## A postmortem: Zennで発生した障害の原因と行なった対策のまとめ

https://zenn.dev/catnose99/articles/b1735af8aa0b02 (catnose, 2021)

- **Question:** 「何が起きて、誰のせいで、もう起きないのか」.
- **Answer:** the lead gives the time, the impact, and an apology, and the first sentence under 原因 answers whose fault it was: 「今回の障害は、使用しているクラウドサービスではなく、Zenn自体に原因がありました。」
- **Structure:** four causes in causal order, with one named as the root. 暫定対応 and 根本的な解決策 are separate sections because they answer different questions.
- **Figure:** a 200-byte source and a screenshot of the HTML it expanded into show the blow-up that prose could only assert.
- **What a model tends to write instead:** a template (概要, タイムライン, 影響, 学び) with equal weight on every cause and generic lessons at the end.

## A design decision with its losses: さようなら ImageMagick

https://blog.cybozu.io/entry/2018/08/21/080000 (Cybozu, 2018)

- **Question:** 「なぜやめたのか、何に替えて、何を失ったのか」.
- **Answer:** 「しかし現在、サイボウズから ImageMagick は消え去りました。その理由と、我々が取った代替手段について紹介します。」 It comes in the third paragraph and is repeated before the details.
- **Structure:** the reason carries a number (236 vulnerabilities in 2017), and the losses get their own place: darker PNGs, unsupported BMP variants, and a 99.9% success rate.
- **Figure:** two thumbnails that look the same, then their diff image, make the argument.
- **What a model tends to write instead:** soften or bury the regressions, and end on an inflated "lessons learned".

## A concept built from the reader's doubt: CORSの仕様はなぜ複雑なのか

https://zenn.dev/qnighy/articles/6ff23c47018380 (Masaki Hara, 2021)

- **Question:** not "what is CORS" (the lead leaves that to MDN) but "why was it designed this way".
- **Structure:** it builds a naive protocol, breaks it against a quoted W3C requirement, and repairs it, three times. Each section exists because the previous one left a hole: 「この「プロトコル1」で、CORSの目的である「相手側オリジンの許可を取る」自体は達成できるはずです。しかし、これにはいくつかの問題があります。」
- **Hedges kept:** guesses are marked as guesses (「資料を見つけられていないのですが、ここでは推測で説明します」).
- **What a model tends to write instead:** a table of the final headers with a reason per row, with the guesses stated as fact.

## A figure that carries the text: マイクロサービスにおける決済トランザクション管理

https://engineering.mercari.com/blog/entry/2019-06-07-155849/ (Merpay, 2019)

- **Concrete first:** one 1,000-yen payment, 600 in points and 400 by card.
- **Figure:** a sequence diagram numbers its steps ①–⑦, and the text asks what happens if the process dies at ③ by those numbers: 「上はシステム上何も工夫しない場合のシーケンス図です。」 Without the figure the text cannot be followed.
- **Structure:** 2PC, BASE, and TCC appear only after the reader has felt the problem, and each answers one failure.
- **What a model tends to write instead:** open with definitions of CAP, 2PC, and Saga, and add the diagram as decoration.

## English: Why Discord is switching from Go to Rust

https://discord.com/blog/why-discord-is-switching-from-go-to-rust (Discord, 2020)

- **Answer:** one service and one symptom: "every few minutes we saw large latency spikes that were bad for user experience", traced to Go's garbage collector.
- **Structure:** a heading in the reader's words ("So why 2 minute spikes?"), then the failed fixes in order, so the rewrite reads as the remaining option.
- **Figures:** graphs are the proof, and the prose says what to look at in them.
- **What a model tends to write instead:** a general Go-versus-Rust comparison that skips the dead ends.
