# English

## House style

- Use active voice when the actor is known: "The CLI runs the worker", not "The worker is run".
- Avoid contractions and semicolons.
- Use "must" for requirements and "can" for capabilities. Reserve "may", "might", and "could" for uncertainty, and "would" for counterfactuals. State recommendations as supporting facts: "X avoids Y", not "You should use X".

## Self-check

Run this on the file before saving or posting (hits inside quotes are not violations):

```sh
perl -CSD -Mutf8 -ne 'if(/^\s*```/){$c=!$c;next} next if $c; s/`[^`]*`//g; print "$.: $&\n" while /\b\w+(?:n[\x27’]t|[\x27’](?:ll|re|ve|d))\b|\b(?:it|that|there|let)[\x27’]s\b|\b(?:should|would|may|might|could)\b|;/gi' FILE
```
