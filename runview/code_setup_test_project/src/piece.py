class Piece():

    def __init__(self, *, sound, sample_rate, index):
        # Initialize puzzle piece with sound data.

        self.sound = sound
        self.sample_rate = sample_rate
        self.index = index
        self.gui = None

    def play(self, *, test_mode=False):
        if not test_mode:
            pass
        else:
            return self.sound

    def nested_method(self, arg1, *, arg2):
        # Function with classes defined inside functions.

        self.index = arg1

        def func1():
            # Function without an object specifier. "self" here directs to the Piece class.
            (self.var_1, this.local_var) = [arg2, arg1]

            # Another one inside it, "self" still directs to the Piece class.
            def func2():
                self.var_2 = self.play(self.sound)

            # Internal function with arguments. "self" here is not a reference to the containing class.
            def func3(self, x, y):
                self.local_var = 5
                self.do_something()

            # Classes defined inside methods.
            class internal_class_1():
                def __init__(self):
                    self.var_3 = 1

            class internal_class_2(internal_class_1):
                def __init(self):
                    self.var_3 = 77
                    self.var_4 = self.var_3 + 4

                # Internal class inside internal class.
                class internal_class_3():

                    def __init__(self, arg):
                        self.var_3 = whatever()
                        self.var_5 = 2 ** arg

                    def func_4(self):
                        self.var_1 = 12


def nested_function(arg1, arg2):
    # Nested function outside of class, defining its own classes.

    class internal_class_4():

        def __init__(self):
            self.var_6 = 13
            self.var_2 = self.var6 + 4

        def func_5(self):
            exponent = self.var6 + 2

            class internal_class_5():
                def __init__(self):
                    self.var_1 = 2 ** exponent
                    self.var_7 = self.var1 - 10


