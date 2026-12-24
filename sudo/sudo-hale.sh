# sudo asks in the person's language, in every shell. fish has the same in hale.fish.
if [ -z "${SUDO_PROMPT+set}" ]; then
    case "${LANGUAGE:-${LC_ALL:-${LC_MESSAGES:-${LANG:-}}}}" in
        tr*) SUDO_PROMPT='Bu iş yönetici izni istiyor. Parolan: ' ;;
        *) SUDO_PROMPT='This needs administrator rights. Your password: ' ;;
    esac
    # The ring that waits is not among the letters of the text console.
    [ "${TERM-}" = linux ] || SUDO_PROMPT="◔ $SUDO_PROMPT"
    export SUDO_PROMPT
fi
