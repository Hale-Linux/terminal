function __hale_folder --description 'Prints the way to the current folder, then the folder itself'
    # On Hale /home is a link to /var/home; both are the same place.
    set -l at (string replace -r '^/var/home/' /home/ -- $PWD)
    set -l home (string replace -r '^/var/home/' /home/ -- $HOME)
    test -n "$home"; and test "$home" != /
    and set at (string replace -r -- '^'(string escape --style=regex -- $home)'(?=/|$)' '~' $at)
    # A folder can have any name, also one that would tell the terminal to do something.
    set at (string replace -ra '[[:cntrl:]]' '?' -- (string collect -- $at))

    set -l part (string split / -- $at)
    set -l last $part[-1]
    test -n "$last"; or set last /
    set -l way $part[1..-2]
    if test (count $way) -gt 3; and test (string length -- $at) -gt (math -s0 "$COLUMNS / 2")
        set way $way[1] … $way[-2..]
    end
    if set -q way[1]
        test "$last" = /; and echo; or echo -- (string join / -- $way)/
    else
        echo
    end
    echo -- $last
end
