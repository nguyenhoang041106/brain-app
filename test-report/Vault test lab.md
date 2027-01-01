# Vault test lab 1.0.1 and the brain app 1.0.0

Each run makes made-up vaults, lets the app open them, search them, read notes and make its pages, and compares every file before and after. "Changed 0 files" is the wanted answer. Linux, 1 January 2027.

## seed 1, size normal, edited locked

```
Fine       It runs once
             It took 1.6 seconds and changed 0 files.
Not tried  You write in the notes while it runs
             The upgrade changes no note that was there before, so nobody can write in the same note.
Not tried  A file is held open by another program
             The upgrade changes no file that was there before, so no open file can be in its way.
```

## seed 1, size normal, large

```
Fine       It runs once
             It took 1.6 seconds and changed 0 files.
Fine       A large vault
             It ran through: 5418 files, 9.6 seconds.
```

## seed 1, size normal, once twice again-later empty odd

```
Fine       It runs once
             It took 1.5 seconds and changed 0 files.
Fine       It runs a second time
             The second run left the vault as it was.
Fine       It runs again after you wrote more
             The lines written by hand in 1 note are still there.
Fine       A vault that is nearly empty
             It ran through: 2 files, 0.4 seconds.
Fine       Odd names and odd notes
             It ran through: 643 files, 4.8 seconds.
```

## seed 1, size normal, stopped

```
Fine       It runs once
             It took 1.5 seconds and changed 0 files.
Fine       It is stopped in the middle
             It was stopped before its end 6 times, and was done before that 2 times.
```

## seed 2, size normal, once twice again-later empty odd edited

```
Fine       It runs once
             It took 1.5 seconds and changed 0 files.
Fine       It runs a second time
             The second run left the vault as it was.
Fine       It runs again after you wrote more
             The lines written by hand in 1 note are still there.
Fine       A vault that is nearly empty
             It ran through: 2 files, 0.4 seconds.
Fine       Odd names and odd notes
             It ran through: 643 files, 4.9 seconds.
Not tried  You write in the notes while it runs
             The upgrade changes no note that was there before, so nobody can write in the same note.
```

## seed 2, size normal, stopped

```
Fine       It runs once
             It took 1.5 seconds and changed 0 files.
Fine       It is stopped in the middle
             It was stopped before its end 7 times, and was done before that 1 times.
```

## seed 3, size large, once odd

```
Fine       It runs once
             It took 10.0 seconds and changed 0 files.
Fine       Odd names and odd notes
             It ran through: 5442 files, 12.2 seconds.
```

## seed 3, size small, twice stopped

```
Fine       It runs once
             It took 0.8 seconds and changed 0 files.
Fine       It runs a second time
             The second run left the vault as it was.
Fine       It is stopped in the middle
             It was stopped before its end 7 times, and was done before that 1 times.
```
