module Day01 (frequencies, solve) where

import Aoc.Parse (parseNatural, readLines)
import qualified Data.List as List
import Data.Map.Strict (Map)
import qualified Data.Map.Strict as Map
import Data.Ord (Down(..))

frequencies :: [Integer] -> Map Integer Int
frequencies = List.foldl' count Map.empty
  where
    count counts value = Map.insertWith (+) value 1 counts

solve :: String -> Either String (Integer, Maybe Integer)
solve input = do
  values <- traverse (fmap toInteger . parseNatural) (readLines input)
  let ranked = List.sortOn (Down . snd) (Map.toAscList (frequencies values))
  case take 3 ranked of
    [first, second, third] -> Right (fst first * fst second * fst third, Nothing)
    _ -> Left "Expected at least three distinct values."
