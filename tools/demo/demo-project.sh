#!/usr/bin/env bash
# Make the small project that the demo is recorded in: a cart with a rounding bug,
# relevio installed from this repository, and the handoff of a session that ended
# yesterday. Nothing in it is anybody's real work.
#
#   bash tools/demo/demo-project.sh <relevio repo> <new folder>
set -euo pipefail
repo="$1"; dir="$2"
mkdir "$dir"; cd "$dir"
git init -qb main
git config user.name Sam; git config user.email sam@example.com
git config relevio.dev Sam; git config relevio.main main
cat > cart.py <<'P'
def total(lines, discount=0.0):
    """lines: (unit price, quantity). discount: 0.1 is 10% off."""
    return sum(round(price * quantity * (1 - discount), 2) for price, quantity in lines)
P
cat > test_cart.py <<'P'
import unittest
from cart import total


class CartTest(unittest.TestCase):
    def test_total(self):
        self.assertEqual(total([(10.0, 2), (5.5, 1)]), 25.5)


if __name__ == "__main__":
    unittest.main()
P
bash "$repo/install.sh" >/dev/null
git add -A; git commit -qm "Cart total with discounts"
git switch -qc cart-discounts
yesterday="$(date -d yesterday +%F 2>/dev/null || date -v-1d +%F)"
mkdir -p docs/handoff
cat > "docs/handoff/${yesterday}_cart-discounts.md" <<P
Session: ${yesterday:8:2}-${yesterday:5:2}-${yesterday:2:2} cart discounts
Date: $yesterday
Dev: Sam
Branch: cart-discounts
Commits: none
Areas: cart.py
Resume: claude --resume 3f1c9a52-7d0e-4b8a-9c11-5a2e6f0b7d43
Topics: cart, discounts, rounding
Summary: Discounts work, but some totals are off by a cent; the cause is known and not fixed yet

## Where it stands

Discounts are in. Four lines of 0.99 with 15% off give 3.36, and the invoice says 3.37.

## Pending, in order

1. Round once, on the total. cart.py rounds every line, so the cents add up wrong. Add a test with four lines of 0.99 and 15% off.
2. Refuse a negative quantity.

## Decided by the user

- Asked "round per line or on the total?", they answered "on the total, like the invoices".

## Do not try again, and why

- Decimal everywhere: the API sends floats, and converting them brought the same cent back.

## Not verified

- Totals over 10,000.

## Detail

None.
P
git add -A; git commit -qm "Handoff: cart discounts"
bash .claude/scripts/relevio-panel.sh set >/dev/null <<'P'
<!-- language: en -->

## Waiting for you
```questions
- Release the discounts today? | After the test | Next week
- Refuse a negative quantity? | Yes, with an error | Count it as zero
- Show the discount on the invoice? | Yes | No
```

## Road to the release
```path
- [x] Discounts
- [>] Fix the cent
- [ ] Negative quantity
- [ ] Release
```

## Finished since yesterday
{{finished}}
P
