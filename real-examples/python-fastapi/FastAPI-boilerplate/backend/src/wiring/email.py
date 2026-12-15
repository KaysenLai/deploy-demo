"""The sender the account emails go out through.

Written by the generator in `tools/removal_drill.py`, which a test compares this file against:
imports and literals only. It is its own module because ``hooks`` reaches features that import the
accounts feature back.
"""

from crudauth import EmailSender

from ..infrastructure.email.senders import ConsoleSender

EMAIL_SENDER: EmailSender = ConsoleSender()
