# TxPack Zsh Plugin
# Loads completions dynamically from the txpack binary

if (( $+commands[txpack] )); then
    source <(txpack completion zsh)
fi
