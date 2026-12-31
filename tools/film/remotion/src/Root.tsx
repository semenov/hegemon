import React from 'react';
import {Composition} from 'remotion';
import {Scene, SceneProps} from './Scene';

const empty: SceneProps = {id: '', number: 1, last: false, title: '', name: '', shown: true, frames: 30, pieces: []};

export const Root: React.FC = () => (
  <Composition id="Scene" component={Scene} width={1920} height={1080} fps={30} durationInFrames={30} defaultProps={empty}
    calculateMetadata={({props}) => ({durationInFrames: props.frames})} />
);
