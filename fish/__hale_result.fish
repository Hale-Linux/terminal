function __hale_result --description 'Prints how a command ended: a state of the ring, a word, and the time if it was long'
    set -l code $argv[1]
    set -l time $argv[2]
    test -n "$code"; or set code 0
    test -n "$time"; or set time 0

    set -l tr (set -q __hale_tr; and echo 1; or echo 0)
    set -l state broken
    set -l word
    switch $code
        case 0
            set state whole
        case 126
            set word 'cannot run' çalıştırılamadı
        case 127
            set word 'not found' bulunamadı
        case 130 131 # Ctrl+C is no mistake
            set state stopped
            set word stopped durduruldu
        case 134 139 135 136
            set word crashed çöktü
        case 137
            set word killed 'zorla kapatıldı'
        case 141 # the reader of a pipe had enough
            set state whole
        case 143
            set state stopped
            set word closed kapatıldı
        case '*'
            set word "error $code" "hata $code"
    end

    set -l took
    if test $time -ge 5000
        set -l s (math -s0 "$time / 1000")
        set -l unit s min h
        test $tr = 1; and set unit sn dk sa
        if test $s -lt 60
            set took "$s $unit[1]"
        else if test $s -lt 3600
            set took (math -s0 "$s / 60")" $unit[2] "(math "$s % 60")" $unit[1]"
        else
            set took (math -s0 "$s / 3600")" $unit[3] "(math -s0 "$s % 3600 / 60")" $unit[2]"
        end
    end
    test $state = whole; and test -z "$took"; and return

    echo $state
    set -q word[1]; and echo $word[(math $tr + 1)]; or echo
    test -n "$took"; and echo $took
end
