function fish_command_not_found --description 'Says that there is no such command, and where to look for an app'
    # A name can hold anything that was typed or pasted.
    set -l name (string replace -ra '[[:cntrl:]]' '?' -- (string collect -- $argv[1]))
    set -l tr (set -q __hale_tr; and echo 1; or echo 0)

    # People arrive with habits, and guides are written for other systems.
    set -l wanted $name
    if contains -- $name apt apt-get aptitude yum zypper pacman yay paru apk emerge snap brew
        set wanted
        for word in $argv[2..]
            contains -- $word install add in -S -Sy -Syu -Syyu upgrade update remove; and continue
            string match -q -- '-*' $word; or begin
                set wanted $word
                break
            end
        end
        test $tr = 1; and echo "Hale’de uygulamalar Keşfet’ten kurulur, “$name” yok." >&2
        or echo "On Hale apps come from Discover, there is no “$name”." >&2
    else
        test $tr = 1; and echo "“$name” diye bir komut yok." >&2
        or echo "There is no command called “$name”." >&2
    end

    # The way there is a link: Discover opens with the search already done.
    isatty stderr; and type -q plasma-discover; or return
    string match -qr '^[A-Za-z0-9][A-Za-z0-9.+-]{0,63}$' -- "$wanted"; or return
    set -l link (printf '\e]8;;apt://%s\e\\' $wanted)(set_color yellow)
    set -l done (set_color --reset)(printf '\e]8;;\e\\')
    test $tr = 1; and echo "Uygulama arıyorsan: "$link"Keşfet’te “$wanted” ara"$done >&2
    or echo "Looking for an app? "$link"Search Discover for “$wanted”"$done >&2
end
