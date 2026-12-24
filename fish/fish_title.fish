function fish_title --description 'Names the window after the program that runs, or else after the folder'
    set -l line $argv[1]
    set -q argv[1]; or set line (status current-command)
    set -l host ''
    set -q SSH_TTY; and set host (prompt_hostname)': '
    # Only the program: the rest of the line may be long, and it may hold something private.
    set -l skip 0
    for word in (string split -n ' ' -- $line)
        if test $skip = 1
            set skip 0
            continue
        end
        contains -- $word -u -g; and set skip 1 # sudo -u NAME
        string match -qr '^(sudo|command|exec|time|env|doas|-.*|\w+=.*)$' -- $word; and continue
        set line (path basename -- $word)
        test "$line" = fish; and break
        echo -- $host$line
        return
    end
    set -l folder (__hale_folder)
    test "$folder[2]" = '~'; and set folder[2] Terminal
    echo -- $host$folder[2]
end
