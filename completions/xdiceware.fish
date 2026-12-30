# Fish completions for xdiceware.
# Install by copying this file to ~/.config/fish/completions/, or symlink it.

# The program takes integers as positional arguments, so file completion is
# only useful for --wordlist.
complete -c xdiceware -e
complete -c xdiceware -f

complete -c xdiceware -s h -l help -d 'Show usage and exit'

complete -c xdiceware -l word -x -a '4 5 6 7 8' -d 'Words per passphrase (4-100)'
complete -c xdiceware -l count -x -a '1 2 3 5 10' -d 'Passphrases to generate (1-1000)'

complete -c xdiceware -l format -x -a 1 -d 'Format 1: sk- separated codes'
complete -c xdiceware -l format -x -a 2 -d 'Format 2: sk- code with digit and uppercase suffix'
complete -c xdiceware -l format -x -a 3 -d 'Format 3: letters only'
complete -c xdiceware -l format -x -a 4 -d 'Format 4: letters with digit and uppercase suffix'

complete -c xdiceware -l wordlist -r -F -d 'Read words from a file instead of the built-in list'
