# The shell of Hale. Whatever ~/.config/fish sets stays as it is; to do without this file, put an
# empty one of the same name into ~/.config/fish/conf.d.
status is-interactive; or return

# Turkish or English, like the rest of the desktop. Set and empty means Turkish.
string match -q 'tr*' -- (string match -v '' -- $LANGUAGE $LC_ALL $LC_MESSAGES $LANG)[1]
and set -g __hale_tr

set -q fish_greeting; or set -g fish_greeting

# The line that was sent becomes quiet, so the one that waits is easy to find.
set -q fish_transient_prompt; or set -g fish_transient_prompt 1

# What the last command left behind, noted when a new line begins. Only pressing Enter clears it.
function __hale_line --on-event fish_prompt
    set -l code $status
    set -g __hale_code 0
    set -g __hale_time 0
    test "$status_generation" = "$__hale_generation"; and return
    set -g __hale_generation $status_generation
    set -g __hale_code $code
    set -g __hale_time $CMD_DURATION
end

# Colours by name, never by value: the terminal translates them, so everything on the screen turns
# with day and night. fish marks what comes from its default theme, and only that is replaced.
for ink in \
    'command --bold' 'keyword magenta' 'param white' 'option cyan' 'quote green' 'escape cyan' \
    'operator magenta' 'end magenta' 'redirection magenta' 'comment brblack' 'error red' \
    'autosuggestion brblack' 'valid_path --underline=dotted' 'search_match yellow --bold' \
    'selection --reverse' 'history_current --bold' 'cancel brblack' 'cwd --bold' \
    'cwd_root red' 'user normal' 'host normal' 'host_remote yellow' 'status red'
    set -l part (string split ' ' -- $ink)
    set -l name fish_color_$part[1]
    if not set -q $name; or string match -q -- '--theme=default' $$name
        set -g $name $part[2..] --theme=hale
    end
end
for ink in 'prefix --bold' 'completion white' 'description brblack' 'progress brblack' \
    'selected_background --reverse' 'selected_prefix --bold' 'selected_completion normal' \
    'selected_description normal'
    set -l part (string split ' ' -- $ink)
    set -l name fish_pager_color_$part[1]
    if not set -q $name; or string match -q -- '--theme=default' $$name
        set -g $name $part[2..] --theme=hale
    end
end
set -e ink

# Only backgrounds need a value. fish asks the terminal for its own at every prompt and says so when
# that has changed.
function __hale_mood --on-variable fish_terminal_color_theme
    set -l row --reverse
    test "$fish_terminal_color_theme" = dark; and set row --background={night.hover}
    test "$fish_terminal_color_theme" = light; and set row --background={day.hover}
    for name in fish_pager_color_selected_background fish_color_selection
        string match -q -- '--theme=hale' $$name; and set -g $name $row --theme=hale
    end
end

# Folders in the accent, as in the file manager; archives are not errors, so they are not red.
set -q LS_COLORS
or set -gx LS_COLORS 'rs=0:di=33:ln=36:mh=0:pi=35:so=35:do=35:bd=35:cd=35:or=31:mi=31:su=32:sg=32:tw=33:ow=33:st=33:ex=32'
set -q GREP_COLORS; or set -gx GREP_COLORS 'mt=1;33:fn=36:ln=90:se=90'

# sudo asks in the person's language, with the ring that waits (the text console has no such letter).
if not set -q SUDO_PROMPT
    set -l words 'This needs administrator rights. Your password:'
    set -q __hale_tr; and set words 'Bu iş yönetici izni istiyor. Parolan:'
    set -l ring (set_color yellow)'◔'(set_color --reset)' '
    if test "$TERM" = linux
        set ring ''
    end
    set -gx SUDO_PROMPT "$ring$words "
end
