# ローカルのモデル（Ollama など）には対応しない

gmn が呼ぶのは Gemini API と Agent Platform の Interactions API だけにし、Ollama・LM Studio・llama.cpp などで手元に動かすモデル（ローカルの Gemma を含む）には対応しない。Gemma は Gemini API が提供するもの（`gemma-4-26b-a4b-it` など）だけを使う。

ローカルのランタイムは Interactions API を実装しておらず、`--server-url` で送り先を変えても通じない。対応するには OpenAI 互換 API などへ変換する層を fork に足すことになり、本家との差分が大きくなって、本家のリリースへの追従（ADR 0002）が重くなる。動くのも generate など一部のコマンドに限られ、エージェント・ファイル・動画などのコマンドとの一貫性が崩れる。
