import pytest
from blog import app
from blog import reset_posts


@pytest.fixture(autouse=True)
def clean_posts():
    reset_posts()
    yield
    reset_posts()
