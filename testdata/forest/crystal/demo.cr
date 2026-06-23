module Demo
  class Greeter
    property name : String

    def initialize(@name : String)
    end

    def greet : String
      "Hello, #{@name}"
    end
  end

  def self.run
    g = Greeter.new("World")
    puts g.greet
  end
end
