import os

import falcon

from .images import Collection
from .images import ImageStore
from .images import Item
from .mocks import MockAsync
from .mocks import MockItem
from .mocks import MockSync


def create_app(image_store):
    app = falcon.App()
    app.add_route('/images', Collection(image_store))
    app.add_route('/images/{name}', Item(image_store))
    app.add_route('/mock/sync', MockSync())
    app.add_route('/mock/async', MockAsync())
    app.add_route('/mock/items/{item_id:int}', MockItem())
    return app


def get_app():
    storage_path = os.environ.get('LOOK_STORAGE_PATH', '.')
    image_store = ImageStore(storage_path)
    return create_app(image_store)
