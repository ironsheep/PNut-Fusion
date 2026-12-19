' Four nested CASEs. The open blocks of a method share 256 slots and a CASE takes
' 65 of them, so there is room for three.

PUB main(x)
  case x
    1:
      case x
        2:
          case x
            3:
              case x
                4:
                  x := 5
