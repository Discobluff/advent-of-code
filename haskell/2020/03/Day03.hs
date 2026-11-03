module Day03 where

import qualified Data.Map as Map

data Case = Empty | Tree

type Line = Map.Map Int Case

type Grid = Map.Map Int Line

nextCase :: Int -> (Int, Int) -> (Int, Int)
nextCase nbColumns (line, column) = (line + 1, mod (column+3) nbColumns)

isTree :: Case -> Bool
isTree Tree = True
isTree Empty = False

getCase :: Grid -> (Int, Int) -> Maybe Case
getCase grid (line, column) = case Map.lookup line grid of
    Nothing -> Nothing
    Just l -> Map.lookup column l

getNbColumns :: Grid -> Int
getNbColumns grid = case Map.lookup 0 grid of
    Nothing -> 0
    Just l -> Map.size l

part1Helper :: Grid -> Int -> (Int, Int) -> Int
part1Helper grid size coords = case getCase grid coords of
    Nothing -> 0
    Just cas | isTree cas -> 1 + part1Helper grid size (nextCase size coords)
    _ -> part1Helper grid size (nextCase size coords)

part1 :: Grid -> Int
part1 grid = part1Helper grid (getNbColumns grid) (0, 0)

part2Helper :: (Int -> (Int, Int) -> (Int, Int)) -> Grid -> Int -> (Int, Int) -> Int
part2Helper nextCaseFunc grid size coords = case getCase grid coords of
    Nothing -> 0
    Just cas | isTree cas -> 1 + part2Helper nextCaseFunc grid size (nextCaseFunc size coords)
    _ -> part2Helper nextCaseFunc grid size (nextCaseFunc size coords)

nextCaseGen :: (Int, Int) -> Int -> (Int, Int) -> (Int, Int)
nextCaseGen (pLine, pColumn) nbColumns (line, column) = (line + pLine, mod (column + pColumn) nbColumns)

part2 :: Grid -> Int
part2 grid = foldl (*) 1 (map (\x -> part2Helper (nextCaseGen x) grid (getNbColumns grid) (0, 0)) [(1, 1), (1, 3), (1, 5), (1, 7), (2, 1)])