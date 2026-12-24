function fish_prompt --description 'Where you are and what has happened, and below it the ring'
    set -l quiet (set_color --reset; set_color brblack)
    set -l plain (set_color --reset)
    set -l strong (set_color --reset; set_color --bold)
    set -l warn (set_color --reset; set_color yellow)
    set -l bad (set_color --reset; set_color red)
    set -l now 1
    if contains -- --final-rendering $argv # this line was sent and belongs to the past
        set now 0
        set plain $quiet
        set strong $quiet
        set warn $quiet
        set bad $quiet
    end

    set -l above
    if test "$EUID" = 0
        set -l word administrator
        set -q __hale_tr; and set word yönetici
        set -a above $warn$word
    end
    set -q SSH_TTY; and set -a above $plain(prompt_hostname)

    # The folder; at home there is nothing to say.
    set -l folder (__hale_folder)
    set -l branch (__hale_branch)
    test "$folder[2]" = '~'; and not set -q branch[1]; and set folder
    set -l result (__hale_result $__hale_code $__hale_time)
    set -q folder[2]; and set -a above $quiet$folder[1]$strong$folder[2]
    set -q branch[1]; and set -a above $quiet$branch

    set -l rings ○ ◌
    test "$TERM" = linux; and set rings o o # the letters of the text console have no rings
    set -l ring $plain$rings[1]
    if set -q result[1]
        switch $result[1]
            case broken
                test $now = 1; and set ring $bad$rings[2] # a line that was sent has a command of its own
                set -a above $bad$result[2]
            case stopped
                set -a above $quiet$result[2]
        end
        set -q result[3]; and set -a above $quiet$result[3]
    end

    # The design of a person can ask for another shape, see hale-design. It says the same things.
    set -l shape hale
    set -l wish ~/.local/state/hale/look/prompt
    test -r $wish; and read shape <$wish
    switch "$shape"
        case short # everything in one line, the ring last
            set -q above[1]; and echo -ns (string join '  ' -- $above) '  '
            echo -ns $ring $plain ' '
        case plain # as a shell looks elsewhere: the folder and a sign, no rings
            set -q folder[2]; or set -p above $strong'~'
            set -l sign '$'
            test "$EUID" = 0; and set sign '#'
            echo -ns (string join '  ' -- $above) $plain " $sign "
        case '*'
            set -q above[1]; and string join '  ' -- $above
            echo -ns $ring $plain ' '
    end
end
