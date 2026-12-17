import falcon.asgi

from .cache import MemoryCache
from .config import Config
from .images import Images
from .images import Thumbnails
from .mocks import MockAsync
from .mocks import MockItem
from .mocks import MockSync
from .store import Store


def create_app(config=None):
    config = config or Config()
    cache = MemoryCache(config)
    store = Store(config)
    images = Images(config, store)
    thumbnails = Thumbnails(store)

    app = falcon.asgi.App(middleware=[cache])
    app.add_route('/images', images)
    app.add_route('/images/{image_id:uuid}.jpeg', images, suffix='image')
    app.add_route(
        '/thumbnails/{image_id:uuid}/{width:int}x{height:int}.jpeg', thumbnails
    )
    app.add_route('/mock/sync', MockSync())
    app.add_route('/mock/async', MockAsync())
    app.add_route('/mock/items/{item_id:int}', MockItem())

    return app
