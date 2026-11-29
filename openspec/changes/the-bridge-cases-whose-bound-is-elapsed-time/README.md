# the-bridge-cases-whose-bound-is-elapsed-time

Several cases in internal/ui/telegram answer ok when the package runs alone and fail when the whole repository runs at once, because their bound is elapsed time rather than the thing they claim to measure. A check whose verdict changes between runs is a defect in the check. The change gives those cases a bound that holds under load.
