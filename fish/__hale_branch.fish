function __hale_branch --description "Prints the branch, from git's own files and without starting git"
    set -l at $PWD
    while not test -e "$at/.git"
        test "$at" = /; or test -z "$at"; and return 1
        set at (path dirname -- $at)
    end
    set -l git $at/.git
    set -l line
    if test -f $git # the folder of a submodule or of a second worktree
        read line <$git; or return 1
        set git (string replace -r '^gitdir: *' '' -- $line)
        string match -q '/*' -- $git; or set git $at/$git
    end
    test -r $git/HEAD; and read line <$git/HEAD; or return 1
    if string match -q 'ref: refs/heads/.invalid' -- $line # kept in another format; only git reads it
        set line 'ref: refs/heads/'(command git symbolic-ref --quiet --short HEAD 2>/dev/null)
    end
    set -l name (string replace -r '^ref: refs/heads/' '' -- $line)
    test "$name" = "$line"; and set name (string sub -l 7 -- $line) # no branch, a single commit
    string replace -ra '[[:cntrl:]]' '?' -- $name
end
