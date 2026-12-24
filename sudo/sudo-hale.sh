# sudo asks in the person's language, in every shell. fish has the same in hale.fish.
if [ -z "${SUDO_PROMPT+set}" ]; then
    case "${LANGUAGE:-${LC_ALL:-${LC_MESSAGES:-${LANG:-}}}}" in
        tr*) SUDO_PROMPT='◔ Bu iş yönetici izni istiyor. Parolan: ' ;;
        *) SUDO_PROMPT='◔ This needs administrator rights. Your password: ' ;;
    esac
    export SUDO_PROMPT
fi
