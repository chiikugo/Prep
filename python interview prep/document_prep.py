
class Document:
    def init(self):
        self.self = self
    
    def add_layers(self, id, name, x, y):
        self.id = id
        self.name = name
        self.x = x
        self.y = y

    def update_layer(self, id, changes):

        self.name = changes.get("name")
        
        self.x = changes.get("x")
        self.y = changes.get("y")

    