module Main (main) where

import qualified Day01.Solution as Day01
import qualified Data.Map.Strict as Map
import System.Exit (die)

main :: IO ()
main = do
  let expected = Map.fromList [(3, 1), (7, 2)]
      actual = Day01.frequencies [7, 3, 7]
  if actual == expected
    then pure ()
    else die ("Expected frequencies " ++ show expected ++ ", got " ++ show actual)

  let input = unlines
        [ "57", "57", "55", "57", "76", "78", "57"
        , "45", "43", "78", "43", "76", "43", "78"
        , "57", "45", "57", "76", "43", "43", "76"
        ]
  case Day01.solve input of
    Right (186276, Just 193050) -> pure ()
    Right (186276, part2) -> die ("Expected Part 2 to return Just 193050, got " ++ show part2)
    result -> die ("Expected Part 1 to return 186276, got " ++ show result)
